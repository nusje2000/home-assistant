package main

import (
	"flag"
	"fmt"

	"github.com/fatih/color"
	"github.com/kardianos/service"
	"github.com/nusje2000/pc-mqtt-monitor/internal/program"
)


func main() {
	svcFlag := flag.String("service", "", "Control the system service.")
	flag.Parse()


	svcConfig := &service.Config{
		Name:        "pc-mqtt-monitor",
		DisplayName: "PC MQTT Monitor",
		Description: "A service that monitors PC metrics and publishes them to MQTT.",
	}

	prg := &program.Program{}

	s, err := service.New(prg, svcConfig)
	if err != nil {
		fmt.Println("Error creating service:", err)
		return
	}

	if len(*svcFlag) != 0 {
		color.New(color.BgBlue).Add(color.FgBlack).Println("[pc-mqtt-monitor: Service action]")
		color.New(color.FgBlue).Println("> ", *svcFlag)
		fmt.Println()

		err := service.Control(s, *svcFlag)
		if err != nil {
			color.New(color.BgRed).Add(color.FgBlack).Println("[ERROR] Service action failed")
			color.Red("%s", err)
			fmt.Println()
			color.Blue("<?> Valid actions: %q", service.ControlAction)
		}
		return
	}

	err = s.Run()
	if err != nil {
		fmt.Println("Error running service:", err)
	}
}

