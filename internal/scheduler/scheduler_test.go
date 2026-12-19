package scheduler

import (
	"strings"
	"testing"
)

func TestRenderTemplates(t *testing.T) {
	svc := RenderSystemdService("/usr/local/bin/matiz")
	if !strings.Contains(svc, `ExecStart="/usr/local/bin/matiz" solar`) {
		t.Fatalf("service inválido:\n%s", svc)
	}
	tmr := RenderSystemdTimer()
	if !strings.Contains(tmr, "OnUnitActiveSec=5min") || !strings.Contains(tmr, "WantedBy=timers.target") {
		t.Fatalf("timer inválido:\n%s", tmr)
	}
	plist := RenderLaunchdPlist("/usr/local/bin/matiz")
	if !strings.Contains(plist, "<integer>300</integer>") || !strings.Contains(plist, launchdLabel) {
		t.Fatalf("plist inválido:\n%s", plist)
	}
}
