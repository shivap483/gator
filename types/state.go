package types

import (
	"github.com/shivap483/gator/internal/config"
	"github.com/shivap483/gator/internal/database"
)

type State struct {
	Cfg *config.Config
	Db  *database.Queries
}
