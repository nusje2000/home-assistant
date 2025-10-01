package mqtt

import (
	"encoding/json"

	mqttClient "github.com/eclipse/paho.mqtt.golang"
)

type MqttDiscoveryAvailability struct {
	Topic               string `json:"topic"`
	PayloadAvailable    string `json:"payload_available"`
	PayloadNotAvailable string `json:"payload_not_available"`
}

type MqttDiscoveryDevice struct {
	Identifiers  []string `json:"identifiers"`
	Name         string   `json:"name"`
	Manufacturer string   `json:"manufacturer"`
	Model        string   `json:"model,omitempty"`
}

type Device struct {
	Identifier        string
	Name              string
	Manufacturer      string
	Model             string
	AvailabilityTopic MqttDiscoveryAvailability
	DiscoveryPayload  MqttDiscoveryDevice
	client            mqttClient.Client
}

func (device *Device) Connect() {
	token := device.client.Connect()
	token.Wait()
}

func (device *Device) IsConnected() bool {
	return device.client.IsConnectionOpen()
}

func (device Device) PublishEntityDiscovery(topic string, payload any) {
	payload, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}

	token := device.client.Publish(topic, 0, true, payload)
	token.Wait()
}

func (device Device) PublishAvailability(available bool) {
	payload := device.AvailabilityTopic.PayloadNotAvailable
	if available {
		payload = device.AvailabilityTopic.PayloadAvailable
	}

	token := device.client.Publish(device.AvailabilityTopic.Topic, 0, true, payload)
	token.Wait()
}

func CreateDevice(clientOptions *mqttClient.ClientOptions) Device {
	id := getHostID()
	name := "PC Metrics"
	manufacturer := "Nusteling Solutions"

	device := Device{
		Identifier: getHostID(),
		AvailabilityTopic: MqttDiscoveryAvailability{
			Topic:               "system/" + id + "/availability",
			PayloadAvailable:    "online",
			PayloadNotAvailable: "offline",
		},
		DiscoveryPayload: MqttDiscoveryDevice{
			Identifiers:  []string{id},
			Name:         name,
			Manufacturer: manufacturer,
		},
	}

	clientOptions.SetWill(device.AvailabilityTopic.Topic, "offline", 0, true)
	clientOptions.SetClientID(id)
	device.client = mqttClient.NewClient(clientOptions)

	return device
}
