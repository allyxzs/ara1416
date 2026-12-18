package main

import (
	"math"
	"testing"
)

func TestDynamicPressure(t *testing.T) {
	// n=5 p/cm3, v=400 km/s -> about 1.34 nPa (textbook value)
	if got := DynamicPressureNpa(5, 400); math.Abs(got-1.34) > 0.02 {
		t.Fatalf("pressure = %v", got)
	}
}
func TestRegimes(t *testing.T) {
	if Regime(320) != "slow wind" || Regime(620) != "fast stream" || Regime(1200) == "fast stream" {
		t.Fatal("regime classification wrong")
	}
}
func TestBz(t *testing.T) {
	if BzMeaning(-12) == BzMeaning(8) {
		t.Fatal("bz meaning should differ")
	}
}
func TestStorm(t *testing.T) {
	if StormLevel(4) != "none (quiet to active)" || StormLevel(6) != "G2 geomagnetic storm" || StormLevel(9) != "G5 geomagnetic storm" {
		t.Fatal("storm scale wrong")
	}
}
func TestAuroraBoundary(t *testing.T) {
	if AuroraBoundaryLat(0) != 67 || AuroraBoundaryLat(5) != 57 {
		t.Fatal("boundary wrong")
	}
}
func TestValidate(t *testing.T) {
	if _, err := Analyze(Reading{SpeedKms: 400, DensityPcm3: 5, BzNt: 0, Kp: 12}); err == nil {
		t.Fatal("kp 12 should fail")
	}
}
func TestMonitorDemo(t *testing.T) {
	out, err := Monitor(MonitorInput{Readings: DemoReadings})
	if err != nil || out["max_kp"] != 6.0 || out["readings"] != 4 {
		t.Fatalf("demo monitor: %v %v", out, err)
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("grafico not deterministic")
	}
}
