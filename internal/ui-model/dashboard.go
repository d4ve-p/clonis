package uimodel

import (
	"github.com/d4ve-p/clonis/internal/database"
	"github.com/d4ve-p/clonis/internal/model"
)

type PageMeta struct {
	Title       string
	Description string
	Robots      string
}

type DashboardData struct {
	Meta         PageMeta
	User         bool
	Paths        []database.Path
	PathCount    int
	Logs         []model.LogEntry
	Settings     map[string]string
	DriveLinked  bool
	LastRun      string
	LatestStatus string
	NextRun      string
	NextRunError bool
	FlashType    string
	FlashMessage string
}

type LoginData struct {
	Meta  PageMeta
	User  bool
	Error string
}
