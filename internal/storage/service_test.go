package storage

import (
	"context"
	"testing"
)

func TestParseLsblkJSON(t *testing.T) {
	sample := []byte(`{
		"blockdevices": [
			{
				"name": "loop0",
				"path": "/dev/loop0",
				"type": "loop",
				"size": 104857600
			},
			{
				"name": "nvme0n1",
				"path": "/dev/nvme0n1",
				"type": "disk",
				"size": 500107862016,
				"model": "Samsung SSD 970 EVO 500GB",
				"serial": "S466NX0M123456",
				"tran": "nvme",
				"rota": false,
				"rm": false,
				"children": [
					{
						"name": "nvme0n1p2",
						"path": "/dev/nvme0n1p2",
						"type": "part",
						"size": 499000000000,
						"fstype": "ext4",
						"mountpoint": "/"
					}
				]
			},
			{
				"name": "sda",
				"path": "/dev/sda",
				"type": "disk",
				"size": 4000787030016,
				"model": "WDC WD40EFZX",
				"tran": "sata",
				"rota": true,
				"rm": false,
				"children": [
					{
						"name": "sda1",
						"path": "/dev/sda1",
						"type": "part",
						"size": 4000785000000,
						"fstype": "ext4",
						"mountpoint": "/DATA",
						"label": "DATA"
					}
				]
			}
		]
	}`)

	drives, err := parseLsblkJSON(sample)
	if err != nil {
		t.Fatalf("parseLsblkJSON: %v", err)
	}
	if len(drives) != 2 {
		t.Fatalf("expected 2 drives, got %d: %+v", len(drives), drives)
	}
	if drives[0].Name != "nvme0n1" || drives[0].DriveType != "NVMe SSD" || len(drives[0].Partitions) != 1 {
		t.Fatalf("unexpected first drive: %+v", drives[0])
	}
	if drives[1].Name != "sda" || drives[1].DriveType != "HDD" || drives[1].Partitions[0].Mountpoint != "/DATA" {
		t.Fatalf("unexpected second drive: %+v", drives[1])
	}
}

func TestParseSmartctlJSONNVMeAndATA(t *testing.T) {
	nvmeSample := []byte(`{
		"model_name": "Samsung SSD 970 EVO",
		"serial_number": "S466",
		"firmware_version": "2B2QEXE7",
		"device": {"protocol": "NVMe"},
		"smart_status": {"passed": true},
		"temperature": {"current": 38},
		"nvme_smart_health_information_log": {
			"critical_warning": 0,
			"temperature": 38,
			"available_spare": 100,
			"available_spare_threshold": 10,
			"percentage_used": 4,
			"power_cycles": 42,
			"power_on_hours": 1234,
			"unsafe_shutdowns": 2,
			"media_errors": 0
		}
	}`)

	detail, err := parseSmartctlJSON("/dev/nvme0n1", nvmeSample)
	if err != nil {
		t.Fatalf("parseSmartctlJSON nvme: %v", err)
	}
	if !detail.Available || detail.Passed == nil || !*detail.Passed {
		t.Fatalf("expected passed nvme smart, got %+v", detail)
	}
	if detail.TemperatureC == nil || *detail.TemperatureC != 38 {
		t.Fatalf("expected temp 38, got %+v", detail.TemperatureC)
	}
	if detail.PercentageUsed == nil || *detail.PercentageUsed != 4 {
		t.Fatalf("expected percentageUsed 4, got %+v", detail.PercentageUsed)
	}
	if len(detail.Attributes) < 5 {
		t.Fatalf("expected nvme attributes, got %d", len(detail.Attributes))
	}

	ataSample := []byte(`{
		"model_name": "WDC WD40EFZX",
		"device": {"protocol": "ATA"},
		"smart_status": {"passed": true},
		"temperature": {"current": 34},
		"power_on_time": {"hours": 9000},
		"ata_smart_attributes": {
			"table": [
				{"id": 5, "name": "Reallocated_Sector_Ct", "value": 100, "worst": 100, "thresh": 140, "when_failed": "", "raw": {"value": 0, "string": "0"}},
				{"id": 194, "name": "Temperature_Celsius", "value": 116, "worst": 104, "thresh": 0, "when_failed": "", "raw": {"value": 34, "string": "34"}}
			]
		}
	}`)
	ataDetail, err := parseSmartctlJSON("/dev/sda", ataSample)
	if err != nil {
		t.Fatalf("parseSmartctlJSON ata: %v", err)
	}
	if !ataDetail.Available || len(ataDetail.Attributes) != 2 {
		t.Fatalf("expected 2 ata attributes, got %+v", ataDetail)
	}
}

func TestCollectOverviewSmoke(t *testing.T) {
	svc := NewService()
	ov := svc.CollectOverview(context.Background())
	if ov.OS == "" || ov.CollectedAt == 0 {
		t.Fatalf("expected valid overview metadata, got %+v", ov)
	}
	if len(ov.Volumes) == 0 || len(ov.Drives) == 0 {
		t.Fatalf("expected at least one volume and drive, got volumes=%d drives=%d", len(ov.Volumes), len(ov.Drives))
	}
}
