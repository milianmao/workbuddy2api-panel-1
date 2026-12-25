//go:build !windows

// hardware_other.go 非 Windows 平台的硬件 id 与平台名。
//
// 桌面端按平台三分（linux / darwin / win32），本面板只部署在 Windows 与 Linux 容器：
//   - linux：读 /var/lib/dbus/machine-id（与 linuxUuid 同源），无短横线时按同样规则
//     补成 UUID 形态；
//   - darwin：ioreg IOPlatformUUID 与 scutil ComputerName 也照抄（面板本身不部署在 mac，
//     但口径留着不花钱，将来跑在 mac 上不用再对一遍客户端）。
package deviceid

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// machineIDPath Linux 机器 id（桌面端 linuxUuid 的固定路径）。
const machineIDPath = "/var/lib/dbus/machine-id"

// darwinNameTimeout 对齐桌面端 Uo（scutil --get ComputerName 1500ms）。
const darwinNameTimeout = 1500 * time.Millisecond

func hardwareMachineID() string {
	switch runtime.GOOS {
	case "darwin":
		return darwinPlatformUUID()
	default:
		return linuxMachineID()
	}
}

// linuxMachineID 对齐 linuxUuid：无短横线且长度 >20 时按 8-4-4-4-余 切成 UUID 形态。
func linuxMachineID() string {
	raw, err := os.ReadFile(machineIDPath)
	if err != nil {
		return ""
	}
	id := strings.TrimSpace(string(raw))
	if id == "" {
		return ""
	}
	if !strings.Contains(id, "-") && len(id) > 20 {
		id = id[:8] + "-" + id[8:12] + "-" + id[12:16] + "-" + id[16:20] + "-" + id[20:]
	}
	return id
}

// darwinPlatformUUID 对齐 osxUuid：`ioreg -rd1 -c IOPlatformExpertDevice`，逐行找
// 含 IOPlatformUUID 的那行再捞 UUID。
func darwinPlatformUUID() string {
	out, err := exec.Command("ioreg", "-rd1", "-c", "IOPlatformExpertDevice").Output()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		if !strings.Contains(line, "IOPlatformUUID") {
			continue
		}
		if m := machineUUIDRe.FindString(line); m != "" {
			return m
		}
	}
	return ""
}

// platformDeviceName macOS 走 `scutil --get ComputerName`（1500ms 超时）；其余平台恒空，
// 上层回落 os.Hostname()。
func platformDeviceName() string {
	if runtime.GOOS != "darwin" {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), darwinNameTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "scutil", "--get", "ComputerName").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
