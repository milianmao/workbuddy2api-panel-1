// hardware_windows.go Windows 硬件 id：注册表 MachineGuid（桌面端 winUuid 的第一顺位）。
package deviceid

import (
	"strings"

	"golang.org/x/sys/windows/registry"
)

// registryMachineGUIDKey / registryMachineGUIDValue 对齐桌面端
// `reg query HKLM\SOFTWARE\Microsoft\Cryptography /v MachineGuid`。
const (
	registryMachineGUIDKey   = `SOFTWARE\Microsoft\Cryptography`
	registryMachineGUIDValue = `MachineGuid`
)

// hardwareMachineID 读 MachineGuid（纯注册表，不 fork 子进程；与 reg query 同源同值）。
// 读不到返回空串 —— 桌面端此时回落 `wmic csproduct get UUID`，本面板不做（wmic 已弃用，
// 拿不到就交给上层走 randomUUID，不为一条弃用命令常驻探测）。
func hardwareMachineID() string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, registryMachineGUIDKey, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	v, _, err := k.GetStringValue(registryMachineGUIDValue)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(v)
}

// platformDeviceName Windows 无额外来源（桌面端 darwin 才走 scutil）。
func platformDeviceName() string { return "" }
