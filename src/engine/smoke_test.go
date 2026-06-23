package engine

import (
	"testing"

	"SunnyPro/src/sunnynet"
)

// TestSunnyNewInstance 是运行时冒烟测试：验证重命名后的 SunnyNet 包
// 能够正常编译并链接（CGO），且在当前机器的工具链上可成功创建抓包实例。
func TestSunnyNewInstance(t *testing.T) {
	s := sunnynet.NewSunny()
	if s == nil {
		t.Fatal("sunnynet.NewSunny() returned nil")
	}
}
