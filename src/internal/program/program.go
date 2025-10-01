package program

import (
	"fmt"
	"time"

	mqttClient "github.com/eclipse/paho.mqtt.golang"
	"github.com/fatih/color"
	"github.com/kardianos/service"
	mqtt "github.com/nusje2000/pc-mqtt-monitor/internal/mqtt"
	"github.com/nusje2000/pc-mqtt-monitor/internal/system"
)

type Program struct{
	stop bool
	Config Config
}


func (p *Program) Start(s service.Service) error {
	system.PrintSensorInformation()

	p.stop = false
	go p.run()

	return nil
}

func (p *Program) run() {
	config, err := LoadConfig()
	if err != nil {
		panic(err)
	}

	PrintConfig(config)

	// opts := mqttClient.NewClientOptions().AddBroker("tcp://localhost:1883")
	opts := mqttClient.NewClientOptions().AddBroker(config.Broker)
	opts.SetConnectTimeout(5 * time.Second)
	opts.SetUsername(config.Username)
	opts.SetPassword(config.Password)
	opts.AutoReconnect = false
	// opts := mqttClient.NewClientOptions().AddBroker("tcp://homeassistant.local:1883")
	// opts.SetUsername("mqtt")
	// opts.SetPassword("mwjERMQW3LwvzCw48Rgs!")

	device := mqtt.CreateDevice(opts)

	runningSensor := mqtt.CreateBinarySensor(
		"system_running",
		"Is running",
		"running",
		true,
		&device,
	)

	cpuLoadSensor := mqtt.CreateSensor(
		"cpu_load_percentage",
		"CPU load (%)",
		"%",
		&device,
	)

	cpuTempSensor := mqtt.CreateSensor(
		"cpu_temperature",
		"CPU Temperature",
		"°C",
		&device,
	)

	memoryUsageSensor := mqtt.CreateSensor(
		"memory_usage_percentage",
		"Memory usage (%)",
		"%",
		&device,
	)

	previousConnectionState := false

	statusDot := color.New(color.FgCyan)
	color.Green("[OK ] Connecting to MQTT broker...")

	for !p.stop {
		if !previousConnectionState {
			device.Connect()
		}

		currentConnectionState := device.IsConnected()

		if !currentConnectionState {
			time.Sleep(config.PollInterval * time.Second)

			if previousConnectionState == true {
				fmt.Println()
				color.Red("[ERR] Disconnected from MQTT broker, retrying")
			}

			previousConnectionState = false

			continue
		}


		if previousConnectionState == false {
			color.Green("[OK ] Connected to MQTT broker, sending discovery messages")

			runningSensor.PublishDiscovery();
			cpuLoadSensor.PublishDiscovery();
			cpuTempSensor.PublishDiscovery();
			memoryUsageSensor.PublishDiscovery();

			device.PublishAvailability(true)
		}

		cpuLoadSensor.PublishValue(
			fmt.Sprintf("%.2f", system.GetCpuUsagePercentage()),
		)
		cpuTempSensor.PublishValue(
			fmt.Sprintf("%.2f", system.GetAvgCpuTemperature()),
		)
		memoryUsageSensor.PublishValue(
			fmt.Sprintf("%.2f", system.GetMemoryUsagePercentage()),
		)

		statusDot.Print(".")

		previousConnectionState = currentConnectionState
		time.Sleep(config.PollInterval * time.Second)
	}
}

func (p *Program) Stop(s service.Service) error {
	color.Blue("\n[INFO] Stopping service...")
	p.stop = true

	return nil
}

