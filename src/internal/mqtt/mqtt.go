package mqtt

import (
	"github.com/shirou/gopsutil/v4/host"
)


func getHostID() string {
	id, err := host.HostID()
	if err != nil {
		id = "unknown_id"
	}

	return id
}
