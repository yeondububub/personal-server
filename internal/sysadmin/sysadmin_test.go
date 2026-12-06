package sysadmin

import "testing"

func TestParseUFW(t *testing.T) {
	verbose := `Status: active
Logging: on (low)
Default: deny (incoming), allow (outgoing), disabled (routed)
New profiles: skip`

	active, defIn, defOut := parseUFWVerbose(verbose)
	if !active || defIn != "deny" || defOut != "allow" {
		t.Fatalf("unexpected verbose parse: active=%v in=%q out=%q", active, defIn, defOut)
	}

	numbered := `Status: active

     To                         Action      From
     --                         ------      ----
[ 1] 22/tcp                     ALLOW IN    Anywhere                   # SSH
[ 2] 8080/tcp                   ALLOW IN    100.64.0.0/10              # Tailscale UI
[ 3] 3306/tcp                   DENY IN     Anywhere
`
	rules := parseUFWNumbered(numbered)
	if len(rules) != 3 {
		t.Fatalf("expected 3 rules, got %d: %+v", len(rules), rules)
	}
	if rules[0].Number != 1 || rules[0].To != "22/tcp" || rules[0].Action != "ALLOW IN" || rules[0].Comment != "SSH" {
		t.Fatalf("unexpected rule 0: %+v", rules[0])
	}
	if rules[1].From != "100.64.0.0/10" || rules[1].Comment != "Tailscale UI" {
		t.Fatalf("unexpected rule 1: %+v", rules[1])
	}
}

func TestFirewallValidators(t *testing.T) {
	if !validatePortSpec("443") || !validatePortSpec("8000:8010") {
		t.Fatalf("expected valid ports to pass")
	}
	if validatePortSpec("0") || validatePortSpec("70000") || validatePortSpec("9000:8000") || validatePortSpec("22;rm -rf") {
		t.Fatalf("expected invalid ports to fail")
	}
	if !validateSourceSpec("") || !validateSourceSpec("any") || !validateSourceSpec("100.64.0.0/10") || !validateSourceSpec("192.168.0.10") {
		t.Fatalf("expected valid sources to pass")
	}
	if validateSourceSpec("not-an-ip") || validateSourceSpec("1.2.3.4;id") {
		t.Fatalf("expected invalid sources to fail")
	}
}

func TestParseSystemctlUnits(t *testing.T) {
	raw := `
cron.service loaded active running Regular background program processing daemon
docker.service loaded active running Docker Application Container Engine
foo.service loaded inactive dead Example inactive service
personal-server.service loaded active running Personal Server Web Desktop
`
	units := parseSystemctlUnits(raw)
	if len(units) != 4 {
		t.Fatalf("expected 4 units, got %d", len(units))
	}
	if !units[0].Important {
		t.Fatalf("expected important units sorted first, got %+v", units[0])
	}
	var foundSelf bool
	for _, u := range units {
		if u.Unit == "personal-server.service" && u.Protected {
			foundSelf = true
		}
	}
	if !foundSelf {
		t.Fatalf("expected personal-server.service to be marked protected")
	}
}

func TestCollectNetworkInterfaces(t *testing.T) {
	ifaces := collectNetworkInterfaces()
	if len(ifaces) == 0 {
		t.Fatalf("expected at least one network interface")
	}
}
