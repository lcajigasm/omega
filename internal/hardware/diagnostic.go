package hardware

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/diagnostic"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/sensors"
)

func Diagnose(ctx context.Context) []diagnostic.Reading {
	b, _ := GetBatteryInfo(ctx)
	battery := batteryReading(b)
	temp := diagnostic.New("temperature", "gopsutil sensors")
	readings, _ := sensors.TemperaturesWithContext(ctx)
	var peak float64
	for _, s := range readings {
		if s.Temperature > peak && s.Temperature < 150 {
			peak = s.Temperature
		}
	}
	if peak > 0 {
		temp.Observe(fmt.Sprintf("Máxima %.1f °C", peak))
		if peak >= 90 {
			temp.Alert("Posible limitación térmica", "Pausar la carga intensiva y revisar ventilación", "Repetir diagnostic en reposo y comprobar si baja de 90 °C")
		}
	}
	memory := diagnostic.New("memory", "gopsutil VirtualMemory")
	low := false
	if m, err := mem.VirtualMemoryWithContext(ctx); err == nil && m.Total > 0 {
		pct := 100 * float64(m.Available) / float64(m.Total)
		memory.Observe(fmt.Sprintf("%.1f%% disponible", pct))
		low = pct < 10
		if low {
			memory.Alert("Riesgo de paginación", "Guardar y cerrar una aplicación inactiva", "Repetir diagnostic y comprobar memoria disponible ≥10%")
		}
	}
	volume := "/"
	if runtime.GOOS == "windows" {
		volume = `C:\`
	}
	storage := diagnostic.New("disk", "gopsutil Usage "+volume)
	if d, err := disk.UsageWithContext(ctx, volume); err == nil && d.Total > 0 {
		pct := 100 * float64(d.Free) / float64(d.Total)
		storage.Observe(fmt.Sprintf("%.1f%% libre", pct))
		if pct < 10 {
			impact := "Poco espacio para actualizaciones"
			if low {
				impact += " y para paginación con memoria escasa"
			}
			storage.Alert(impact, "Mover un archivo grande verificado a otro volumen", "Repetir diagnostic y comprobar espacio libre ≥10%")
		}
	}
	boot := diagnostic.New("boot", "gopsutil BootTime")
	if t, err := host.BootTimeWithContext(ctx); err == nil && t > 0 {
		boot.Observe(time.Unix(int64(t), 0).UTC().Format(time.RFC3339))
	}
	backup := diagnostic.New("backup", "Time Machine")
	if runtime.GOOS == "darwin" {
		backup.Source = "tmutil latestbackup -t"
		sub, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		if out, err := exec.CommandContext(sub, "/usr/bin/tmutil", "latestbackup", "-t").Output(); err == nil {
			backup = backupReading(string(out), time.Now())
		}
	}
	return []diagnostic.Reading{battery, temp, memory, storage, boot, backup}
}

func batteryReading(b *BatteryHealth) diagnostic.Reading {
	r := diagnostic.New("battery", runtime.GOOS+" GetBatteryInfo")
	if b == nil || !b.Present || !b.Supported {
		return r
	}
	if b.CapacityKnown {
		r.Observe(fmt.Sprintf("%.1f%% de capacidad de diseño", b.MaxCapacityPct))
	}
	if b.Condition != "" && b.Condition != unknown {
		if r.Status == "observed" {
			r.Evidence += " · " + b.Condition
		} else {
			r.Observe(b.Condition)
		}
	}
	condition := strings.ToLower(b.Condition)
	if b.CapacityKnown && b.MaxCapacityPct < 80 || strings.Contains(condition, "service") || strings.Contains(condition, "replace") {
		r.Alert("Autonomía reducida", "Activar ahorro de energía y revisar el estado con el fabricante", "Comparar autonomía bajo la misma carga y repetir diagnostic")
	}
	return r
}

func backupReading(raw string, now time.Time) diagnostic.Reading {
	r := diagnostic.New("backup", "tmutil latestbackup -t")
	stamp := regexp.MustCompile(`\d{4}-\d{2}-\d{2}-\d{6}`).FindString(raw)
	if t, err := time.ParseInLocation("2006-01-02-150405", stamp, now.Location()); err == nil && !t.After(now) {
		r.Observe(t.Format(time.RFC3339))
		if now.Sub(t) > 7*24*time.Hour {
			r.Alert("Más de una semana de cambios sin copia detectada", "Conectar el destino de Time Machine", "Repetir diagnostic tras la copia y confirmar la fecha")
		}
	}
	return r
}
