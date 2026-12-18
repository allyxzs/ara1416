package main

import (
	"fmt"
	"math"
)

type Reading struct {
	SpeedKms    float64 `json:"speed_kms"`
	DensityPcm3 float64 `json:"density_pcm3"`
	BzNt        float64 `json:"bz_nt"`
	Kp          float64 `json:"kp"`
}

type MonitorInput struct {
	Reading
	Readings []Reading `json:"readings"`
}

// DynamicPressureNpa: P = m_p * n * v^2, n in p/cm3, v in km/s -> nPa.
func DynamicPressureNpa(densityPcm3, speedKms float64) float64 {
	return 1.6726e-6 * densityPcm3 * speedKms * speedKms
}

func Regime(speed float64) string {
	switch {
	case speed < 350:
		return "slow wind"
	case speed < 500:
		return "normal wind"
	case speed < 700:
		return "fast stream"
	default:
		return "extreme stream (CME-like speeds)"
	}
}

func BzMeaning(bz float64) string {
	switch {
	case bz <= -10:
		return "strongly southward: efficient coupling, storm growth likely"
	case bz < 0:
		return "southward: coupling favoured"
	case bz == 0:
		return "near zero: little coupling either way"
	default:
		return "northward: magnetosphere mostly shielded"
	}
}

func StormLevel(kp float64) string {
	if kp < 5 {
		return "none (quiet to active)"
	}
	return fmt.Sprintf("G%d geomagnetic storm", int(math.Min(kp, 9))-4)
}

// AuroraBoundaryLat is a rough oval-boundary latitude for a given Kp.
func AuroraBoundaryLat(kp float64) float64 {
	lat := 67 - 2*kp
	if lat < 40 {
		lat = 40
	}
	return lat
}

func Validate(r Reading) error {
	if r.SpeedKms < 0 || r.SpeedKms > 3000 {
		return fmt.Errorf("speed_kms out of range 0-3000")
	}
	if r.DensityPcm3 < 0 || r.DensityPcm3 > 500 {
		return fmt.Errorf("density_pcm3 out of range 0-500")
	}
	if r.Kp < 0 || r.Kp > 9 {
		return fmt.Errorf("kp out of range 0-9")
	}
	return nil
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

func Analyze(r Reading) (map[string]any, error) {
	if err := Validate(r); err != nil {
		return nil, err
	}
	return map[string]any{
		"speed_kms": r.SpeedKms, "density_pcm3": r.DensityPcm3, "bz_nt": r.BzNt, "kp": r.Kp,
		"dynamic_pressure_npa": round2(DynamicPressureNpa(r.DensityPcm3, r.SpeedKms)),
		"regime":               Regime(r.SpeedKms),
		"bz_meaning":           BzMeaning(r.BzNt),
		"storm":                StormLevel(r.Kp),
		"aurora_boundary_lat":  AuroraBoundaryLat(r.Kp),
	}, nil
}

var DemoReadings = []Reading{
	{SpeedKms: 380, DensityPcm3: 6.0, BzNt: 2, Kp: 2},
	{SpeedKms: 450, DensityPcm3: 9.5, BzNt: -4, Kp: 4},
	{SpeedKms: 620, DensityPcm3: 8.5, BzNt: -12, Kp: 6},
	{SpeedKms: 560, DensityPcm3: 5.2, BzNt: -6, Kp: 5},
}

func Monitor(in MonitorInput) (map[string]any, error) {
	if len(in.Readings) == 0 {
		return Analyze(in.Reading)
	}
	var sumSpeed, sumPressure, maxKp, minBz float64
	minBz = math.Inf(1)
	rows := make([]map[string]any, 0, len(in.Readings))
	for _, r := range in.Readings {
		row, err := Analyze(r)
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
		sumSpeed += r.SpeedKms
		sumPressure += DynamicPressureNpa(r.DensityPcm3, r.SpeedKms)
		if r.Kp > maxKp {
			maxKp = r.Kp
		}
		if r.BzNt < minBz {
			minBz = r.BzNt
		}
	}
	peak := rows[len(rows)-1]
	for _, row := range rows {
		if row["kp"].(float64) == maxKp {
			peak = row
			break
		}
	}
	n := float64(len(in.Readings))
	return map[string]any{
		"readings": len(in.Readings), "mean_speed_kms": round2(sumSpeed / n),
		"mean_dynamic_pressure_npa": round2(sumPressure / n),
		"max_kp": maxKp, "min_bz_nt": minBz, "peak_storm": StormLevel(maxKp),
		"dynamic_pressure_npa": peak["dynamic_pressure_npa"],
		"regime": peak["regime"], "rows": rows,
	}, nil
}
