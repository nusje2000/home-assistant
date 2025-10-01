package mqtt

type MqttBinarySensorDiscovery struct {
	Name         string                      `json:"name"`
	StateTopic  string                      `json:"state_topic"`
	UniqueId     string                      `json:"unique_id"`
	DeviceClass  string                      `json:"device_class,omitempty"`
	Availability []MqttDiscoveryAvailability `json:"availability"`
	Device       MqttDiscoveryDevice         `json:"device"`
	PayloadOn    string                      `json:"payload_on,omitempty"`
	PayloadOff   string                      `json:"payload_off,omitempty"`
}

type BinarySensor struct {
	discoveryPayload  MqttBinarySensorDiscovery
	discoveryTopic    string
	device            *Device
	StateTopic        string
	DefaultState      bool
}

func (sensor BinarySensor) PublishDiscovery() {
	sensor.device.PublishEntityDiscovery(sensor.discoveryTopic, sensor.discoveryPayload)
}	

func CreateBinarySensor(id string, name string, deviceClass string, defaultValue bool, device *Device) BinarySensor {
	return BinarySensor{
		discoveryTopic:   "homeassistant/binary_sensor/" + device.Identifier + "/" + id + "/config",
		discoveryPayload: MqttBinarySensorDiscovery{
			Name:        name,
			StateTopic: device.AvailabilityTopic.Topic,
			UniqueId:    device.Identifier + "_" + id,
			DeviceClass: deviceClass,
			PayloadOn:   device.AvailabilityTopic.PayloadAvailable,
			PayloadOff:  device.AvailabilityTopic.PayloadNotAvailable,
			Device:      device.DiscoveryPayload,
		},
		device:           device,
		StateTopic:        "system/" + device.Identifier + "/" + id,
		DefaultState: 	   defaultValue,
	}
}

