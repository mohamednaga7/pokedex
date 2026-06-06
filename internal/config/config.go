package config

import "github.com/mohamednaga7/pokedex/internal/pokecache"

type Config struct {
	Next     string
	Previous string
	Cache    *pokecache.Cache
}
