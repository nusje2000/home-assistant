package mqtt

type MqttSensorDiscovery struct {
	Name              string                      `json:"name"`
	State_topic       string                      `json:"state_topic"`
	UnitOfMeasurement string                      `json:"unit_of_measurement,omitempty"`
	UniqueId          string                      `json:"unique_id"`
	Availability      []MqttDiscoveryAvailability `json:"availability"`
	Device            MqttDiscoveryDevice         `json:"device"`
}

type Sensor struct {
	discoveryPayload  MqttSensorDiscovery
	discoveryTopic    string
	device            *Device
	StateTopic        string
}

func (sensor Sensor) PublishValue(value string) {
	token := sensor.device.client.Publish(sensor.StateTopic, 0, false, value)

	token.Wait()
}

func (sensor Sensor) PublishDiscovery() {
	sensor.device.PublishEntityDiscovery(sensor.discoveryTopic, sensor.discoveryPayload)
}

func CreateSensor(id string, name string, unitOfMeasurement string, device *Device) Sensor {
	discoveryPayload := MqttSensorDiscovery{
		Name:              name,
		State_topic:       "system/" + device.Identifier + "/" + id,
		UnitOfMeasurement: unitOfMeasurement,
		UniqueId:          device.Identifier + "_" + id,
		Availability: []MqttDiscoveryAvailability{
			device.AvailabilityTopic,
		},
		Device: device.DiscoveryPayload,
	}

	return Sensor{
		discoveryPayload:  discoveryPayload,
		discoveryTopic:    "homeassistant/sensor/" + device.Identifier + "/" + id + "/config",
		StateTopic:        "system/" + device.Identifier + "/" + id,
		device:            device,
	}
}

