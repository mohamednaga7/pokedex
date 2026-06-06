package config

import (
	"github.com/mohamednaga7/pokedex/internal/dtos"
	"github.com/mohamednaga7/pokedex/internal/pokecache"
)

type Config struct {
	Next     string
	Previous string
	Cache    *pokecache.Cache
	Pokedex  map[string]dtos.Pokemon
}
