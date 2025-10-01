package system

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/sensors"
)

func PrintSensorInformation() {
	temps, err := sensors.SensorsTemperatures()
	if err != nil {
		panic(err)
	}

	for _, temprature := range temps {
		color.New(color.BgCyan).Add(color.FgBlack).Print("[SENSOR DETECTED]")
		color.New(color.FgCyan).Printf(" %s ", temprature.SensorKey)
		color.New(color.FgWhite).Printf("(%.02f)", temprature.Temperature)
		color.New(color.Reset).Println()
	}

	fmt.Println()
}

func GetCpuUsagePercentage() float64 {
	percentages, _ := cpu.Percent(0, false)
	if len(percentages) > 0 {
		return percentages[0]
	}

	return -1
}

func GetAvgCpuTemperature() float64 {
	temps, _ := sensors.SensorsTemperatures()

	// Probably windows with only a single sensor
	if len(temps) == 1 {
		return temps[0].Temperature
	}

	// Average all "PMU tdie" sensors (Apple Silicon)
	var sum float64
	var count int
	for _, t := range temps {
		if strings.HasPrefix(t.SensorKey, "PMU tdie") {
			sum += t.Temperature
			count++
		}
	}

	if count == 0 {
		return -1
	}

	return sum / float64(count)
}
