package qimei

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/misakano7545/workbuddy2api-panel/internal/safefile"
)

// Store 每账号一枚 qimei36 的缓存：内存 → 磁盘 → 现场签发。
//
// **Get 永不阻塞**：未命中时把签发丢到后台，本次返回空串，调用方据此**省略** qimei36
// 字段（桌面端 SDK 失败时就是这个行为 —— 省略，而不是编一个）。上报路径有 20 多个
// 调用点，不能因为一台新账号的第一条上报去等 snowflake。
//
// 落盘用 safefile（临时文件 + fsync + rename + .bak 回退）：设备指纹是长期身份，
// 掉电留下半截文件等于换了一台设备。
type Store struct {
	dir string
	hc  *http.Client

	// PrimeConcurrency 控制后台预热并发度（<=0 默认 2），避免宿主机/代理出口瞬时齐射。
	PrimeConcurrency int
	// PrimeDelay 控制后台预热单个 worker 两次签发之间的间隔（<0 视作 0）。
	PrimeDelay time.Duration

	mu       sync.Mutex
	mem      map[string]string
	inflight map[string]bool
	doForUID func(uid string, req *http.Request) (*http.Response, error)

	// mintFn 签发实现（测试注入点）；nil → 走 snowflake。
	mintFn func(ctx context.Context, uid string) (string, error)
	// logFn 日志出口；nil → 标准 log。
	logFn func(format string, args ...any)
}

// NewStore 建一个缓存，dir 是存放目录（面板传 state 同目录下的 device/）。
func NewStore(dir string) *Store {
	return &Store{
		dir:              dir,
		hc:               &http.Client{Timeout: 15 * time.Second},
		PrimeConcurrency: 2,
		PrimeDelay:       300 * time.Millisecond,
		mem:              map[string]string{},
	}
}

// SetDoer 注入按账号执行的 HTTP 发送函数（如经代理池按 uid 选出口）。
// 传 nil 回退到 Store 自带默认直连 client。
func (s *Store) SetDoer(fn func(uid string, req *http.Request) (*http.Response, error)) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.doForUID = fn
	s.mu.Unlock()
}

// record 落盘格式。uid 一并存下，文件名是 uid 的哈希，读回来能核对有没有串号。
type record struct {
	UID      string `json:"uid"`
	Qimei36  string `json:"qimei36"`
	AppKey   string `json:"appKey"`
	MintedAt int64  `json:"mintedAt"`
}

func (s *Store) path(uid string) string {
	sum := sha256.Sum256([]byte(uid))
	// uid 本身是 UUID，但文件名不假设这一点：哈希掉一切非法字符，也顺带不把 uid
	// 明文写进文件名。
	return filepath.Join(s.dir, "qimei", hex.EncodeToString(sum[:8])+".json")
}

// Get 返回该账号的 qimei36；拿不到返回空串（调用方省略字段）。
//
// 命中顺序：内存 → 磁盘 → 触发后台签发（本次仍返回空串）。
func (s *Store) Get(uid string) string {
	if s == nil || uid == "" {
		return ""
	}
	s.mu.Lock()
	if q, ok := s.mem[uid]; ok {
		s.mu.Unlock()
		return q
	}
	s.mu.Unlock()

	if q := s.load(uid); q != "" {
		s.mu.Lock()
		s.mem[uid] = q
		s.mu.Unlock()
		return q
	}

	s.mu.Lock()
	if s.inflight == nil {
		s.inflight = map[string]bool{}
	}
	busy := s.inflight[uid]
	if !busy {
		s.inflight[uid] = true
	}
	s.mu.Unlock()
	if !busy {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			q, err := s.Mint(ctx, uid)
			s.mu.Lock()
			delete(s.inflight, uid)
			s.mu.Unlock()
			if err != nil {
				s.logf("WARN: qimei: 账号 %s 签发失败，本次上报省略 qimei36：%v", uid, err)
				return
			}
			s.logf("qimei: 账号 %s 已签发 %s（首次上报会缺这个字段，后续补齐）", uid, q)
		}()
	}
	return ""
}

// Mint 同步签发一枚并落盘（Get 的后台路径与 Prime 都走这里）。
func (s *Store) Mint(ctx context.Context, uid string) (string, error) {
	if s == nil || uid == "" {
		return "", errors.New("qimei: 空 uid")
	}
	s.mu.Lock()
	mintFn := s.mintFn
	doFn := s.doForUID
	s.mu.Unlock()
	if mintFn == nil {
		mintFn = func(ctx context.Context, uid string) (string, error) {
			if doFn != nil {
				return mintWithDo(ctx, ProfileFor(uid), func(req *http.Request) (*http.Response, error) {
					return doFn(uid, req)
				})
			}
			return mint(ctx, ProfileFor(uid), s.hc)
		}
	}
	q, err := mintFn(ctx, uid)
	if err != nil {
		return "", err
	}
	if !len36Hex(q) {
		return "", fmt.Errorf("qimei: 签发结果不是 36 位十六进制: %q", q)
	}

	s.mu.Lock()
	s.mem[uid] = q
	s.mu.Unlock()

	if err := s.persist(uid, q); err != nil {
		// 记忆化已生效，只是没落盘：本次进程内照常用，重启会重新签发。
		s.logf("WARN: qimei: 账号 %s 落盘失败（内存里仍有效，重启会重新签发）：%v", uid, err)
	}
	return q, nil
}

// persist 原子落盘一枚已签发的值。
func (s *Store) persist(uid, qimei36 string) error {
	rec, err := json.Marshal(record{UID: uid, Qimei36: qimei36, AppKey: AppKey, MintedAt: time.Now().UnixMilli()})
	if err != nil {
		return err
	}
	path := s.path(uid)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return safefile.Write(path, rec, 0o600)
}

// Seed 手工钉一枚 qimei36（落盘 + 记忆化），跳过签发。
//
// 用途：已有真机签发值时直接沿用（例如从桌面端 qimei-cache.json 里取到的真值），
// 不必让面板自己造一台虚拟设备。值不合法则报错、不落盘。
func (s *Store) Seed(uid, qimei36 string) error {
	if s == nil || uid == "" {
		return errors.New("qimei: 空 uid")
	}
	if !len36Hex(qimei36) {
		return fmt.Errorf("qimei: %q 不是 36 位小写十六进制", qimei36)
	}
	if err := s.persist(uid, qimei36); err != nil {
		return err
	}
	s.mu.Lock()
	s.mem[uid] = qimei36
	s.mu.Unlock()
	return nil
}

// LoadCached 同步加载磁盘上已缓存的 qimei36 到内存，不发起任何网络请求。
func (s *Store) LoadCached(uids ...string) {
	if s == nil {
		return
	}
	for _, uid := range uids {
		if uid == "" {
			continue
		}
		s.mu.Lock()
		_, have := s.mem[uid]
		s.mu.Unlock()
		if have {
			continue
		}
		if q := s.load(uid); q != "" {
			s.mu.Lock()
			s.mem[uid] = q
			s.mu.Unlock()
		}
	}
}

// Prime 启动时预热：把已签发的读进内存，没签发的受控后台签发。
// 不阻塞返回 —— 装配阶段不该等 snowflake。
func (s *Store) Prime(uids ...string) {
	s.PrimeContext(context.Background(), uids...)
}

// PrimeContext 同步读入已缓存项，并对未命中的 uid 按有界并发与固定间隔在后台签发。
// ctx 取消后停止领取新任务并取消在途签发。
func (s *Store) PrimeContext(ctx context.Context, uids ...string) {
	if s == nil {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	seen := make(map[string]bool, len(uids))
	var missing []string
	for _, uid := range uids {
		if uid == "" || seen[uid] {
			continue
		}
		seen[uid] = true
		s.mu.Lock()
		_, have := s.mem[uid]
		s.mu.Unlock()
		if have {
			continue
		}
		if q := s.load(uid); q != "" {
			s.mu.Lock()
			s.mem[uid] = q
			s.mu.Unlock()
			continue
		}
		missing = append(missing, uid)
	}
	if len(missing) == 0 || ctx.Err() != nil {
		return
	}
	workers := s.PrimeConcurrency
	if workers <= 0 {
		workers = 2
	}
	if workers > len(missing) {
		workers = len(missing)
	}
	delay := s.PrimeDelay
	if delay < 0 {
		delay = 0
	}
	jobs := make(chan string, len(missing))
	for _, uid := range missing {
		jobs <- uid
	}
	close(jobs)

	for i := 0; i < workers; i++ {
		go func() {
			for {
				if ctx.Err() != nil {
					return
				}
				uid, ok := <-jobs
				if !ok {
					return
				}
				s.mu.Lock()
				_, have := s.mem[uid]
				if s.inflight == nil {
					s.inflight = map[string]bool{}
				}
				busy := s.inflight[uid]
				if !have && !busy {
					s.inflight[uid] = true
				}
				s.mu.Unlock()
				if have || busy {
					continue
				}
				reqCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
				_, err := s.Mint(reqCtx, uid)
				cancel()
				s.mu.Lock()
				delete(s.inflight, uid)
				s.mu.Unlock()
				if err != nil && ctx.Err() == nil {
					s.logf("WARN: qimei: 账号 %s 预热签发失败：%v", uid, err)
				}
				if delay > 0 && ctx.Err() == nil {
					t := time.NewTimer(delay)
					select {
					case <-ctx.Done():
						t.Stop()
						return
					case <-t.C:
					}
				}
			}
		}()
	}
}

// load 读盘并校验：JSON 合法、uid 对得上、qimei36 格式对。任何一条不满足都当没有，
// 让上层重新签发 —— 读到一个坏值比读不到更糟。
func (s *Store) load(uid string) string {
	raw, err := safefile.Read(s.path(uid), nil)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			s.logf("WARN: qimei: 读取 %s 失败：%v", s.path(uid), err)
		}
		return ""
	}
	var rec record
	if err := json.Unmarshal(raw, &rec); err != nil {
		return ""
	}
	if rec.UID != uid || !len36Hex(rec.Qimei36) {
		return ""
	}
	return rec.Qimei36
}

func (s *Store) logf(format string, args ...any) {
	if s.logFn != nil {
		s.logFn(format, args...)
		return
	}
	log.Printf(format, args...)
}
