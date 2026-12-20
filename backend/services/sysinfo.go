package services

import (
	"sync"
	"time"

	"dash_backend/models"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/sensors"
)

const CHECK_INTERVAL = 1500 * time.Millisecond

var currentInfo = models.SysInfo{}
var fetchError error

func StartSysInfoFetching(m *sync.Mutex) {
	for {
		newInfo, newError := FetchSysInfo()
		m.Lock()
		if newError == nil {
			currentInfo = newInfo
		} 
		fetchError = newError
		m.Unlock()
		time.Sleep(8500 * time.Millisecond)
	}
}

func FetchSysInfo() (models.SysInfo, error) {
	cpu_load_percent, err := cpu.Percent(CHECK_INTERVAL, false)
	if err != nil {
		return models.SysInfo{}, err
	}

	tempSensors, err := sensors.SensorsTemperatures()
	var cpu_temp float64
	if err != nil {
		return models.SysInfo{}, err
	}

	for _, v := range tempSensors {
		if v.SensorKey == "coretemp_package_id_0" || v.SensorKey == "PMU tcal" {
			cpu_temp = v.Temperature
			break
		}
	}

	vm, err := mem.VirtualMemory()
	if err != nil {
		return models.SysInfo{}, err
	}
	ram_percent := vm.UsedPercent
	res := models.SysInfo{
		CPU_temp:         cpu_temp,
		CPU_load_percent: cpu_load_percent[0],
		RAM_percent:      ram_percent,
	}
	return res, nil
}

func GetSysInfo(m *sync.Mutex) (models.SysInfo, error) {
	m.Lock()
	new_info := currentInfo
	new_err := fetchError
	m.Unlock()
	return new_info, new_err
}
