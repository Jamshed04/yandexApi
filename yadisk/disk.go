package yadisk

import (
	"golang.org/x/net/context"
)

type SystemFolders struct {
	Applications string `json:"applications"`
	Downloads    string `json:"downloads"`
}

type Disk struct {
	TrashSize     uint          `json:"trash_size"`
	TotalSpace    uint          `json:"total_space"`
	UsedSpace     uint          `json:"used_space"`
	SystemFolders SystemFolders `json:"system_folders"`
}

type DiskService service

func (s *DiskService) Get(ctx context.Context) (*Disk, error) {
	req, err := s.client.NewRequest("GET", "disk", nil)
	if err != nil {
		return nil, err
	}

	disk := new(Disk)
	_, err = s.client.Do(ctx, req, disk)
	if err != nil {
		return nil, err
	}

	return disk, nil
}
