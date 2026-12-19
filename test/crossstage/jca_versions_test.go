// SPDX-FileCopyrightText: 2026 Great Honor <randyinthedev@gmail.com>
// SPDX-License-Identifier: Apache-2.0

package crossstage_test

// JCA JDK 판과 프로바이더별 판(pqcota#12): 수집기의 배포본 결과를 정규화에 잇는다.

import (
	"errors"
	"strings"
	"testing"

	"github.com/randyinthedev-hash/pqcota-discovery/collectors/jvm"
	"github.com/randyinthedev-hash/pqcota-inventory/pkg/inventory/normalize"
)

func versioned(rt *jvm.JDK, bc string) *jvm.Collected {
	c := jvmChain(false, "SUN", "BC")
	c.Runtime = rt
	for i := range c.Providers {
		c.Providers[i].VersionMethod, c.Providers[i].ClassName = jvm.VersionMethodStr, "cls."+c.Providers[i].Name
		c.Providers[i].Version = "21"
		if c.Providers[i].Name == "BC" {
			c.Providers[i].Version = bc
		}
	}
	return c
}

func deriveJca(t *testing.T, members ...jvm.Member) (string, string, string, int) {
	t.Helper()
	r := jvm.BuildDeploymentResult("pay", jvm.GroupDeployments(members)[0])
	fs, err := normalize.DeriveFindings(r, "s", normalize.RulesetVersion)
	if err != nil || len(fs) != 1 {
		t.Fatalf("derive: %v %d", err, len(fs))
	}
	j := fs[0].GetJca()
	return j.GetJdkVendor(), j.GetJdkVersion(), j.GetProvidersSummary(), len(j.GetProviders())
}

const cmdPay = "/opt/jdk/bin/java\x00-jar\x00/opt/pay/app.jar\x00"

// 수집기가 낸 값으로 정규화가 요약한다: 같으면 값 하나, 일부 미관측·출처 불일치·변형 차이는 따로 센다.
func TestCollectorToNormalizeJdkSummary(t *testing.T) {
	t21 := &jvm.JDK{Vendor: "Eclipse Adoptium", Version: "21.0.13", RuntimeVersion: "21.0.13+9-LTS"}
	t17 := &jvm.JDK{Vendor: "Eclipse Adoptium", Version: "17.0.19", RuntimeVersion: "17.0.19+10"}
	at := func(home string, rt, rel *jvm.JDK, bc string) jvm.Member {
		return jvm.Member{JVM: jvm.JVMProc{JavaHome: home, Release: rel, Cmdline: cmdPay}, Collected: versioned(rt, bc)}
	}
	gone := jvm.Member{JVM: jvm.JVMProc{JavaHome: "/opt/jdk", Cmdline: cmdPay}, Err: errors.New("attach refused")}

	for name, c := range map[string]struct {
		ms                     []jvm.Member
		vendor, version, provs string
		nprov                  int
	}{
		"같은 JVM 둘":      {[]jvm.Member{at("/opt/jdk", t21, t21, "1.84"), at("/opt/jdk", t21, t21, "1.84")}, "Eclipse Adoptium", "21.0.13", "", 2},
		"J5b 하나 미관측":    {[]jvm.Member{at("/opt/jdk", t21, nil, "1.84"), gone}, "not observed in 1 of 2 variants", "not observed in 1 of 2 variants", "not observed in 1 of 2 variants", 0},
		"J5 출처 불일치":     {[]jvm.Member{at("/opt/jdk", t21, &jvm.JDK{Vendor: "Eclipse Adoptium", Version: "21.0.14"}, "1.84")}, "Eclipse Adoptium", "sources disagree in 1 of 1 variants", "", 2},
		"J6 JDK 둘":      {[]jvm.Member{at("/opt/jdk21", t21, t21, "1.84"), at("/opt/jdk17", t17, t17, "1.84")}, "Eclipse Adoptium", "varies (2 variants)", "", 2}, // 프로바이더 구조는 같다
		"J7 BC 판 둘":     {[]jvm.Member{at("/opt/jdk", t21, t21, "1.84"), at("/opt/jdk", t21, t21, "1.85")}, "Eclipse Adoptium", "21.0.13", "varies (2 variants)", 0},
		"J5c 판 둘 + 미관측": {[]jvm.Member{at("/opt/jdk21", t21, t21, "1.84"), at("/opt/jdk17", t17, t17, "1.84"), gone}, "not observed in 1 of 3 variants", "varies (3 variants); not observed in 1 of 3 variants", "not observed in 1 of 3 variants", 0},
	} {
		vendor, version, provs, n := deriveJca(t, c.ms...)
		if vendor != c.vendor || version != c.version || provs != c.provs || n != c.nprov {
			t.Errorf("%s: vendor %q version %q providers_summary %q providers %d", name, vendor, version, provs, n)
		}
		if strings.Contains(version, "21.0.13") && strings.Contains(version, ";") {
			t.Errorf("%s: a known value was written into a reason: %q", name, version)
		}
	}
}
