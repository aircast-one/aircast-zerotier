package main

import (
	"github.com/aircast-one/aircast-zerotier/internal/api"
	"github.com/aircast-one/aircast-zerotier/internal/extension"
)

func main() { api.Main("zerotier", extension.Run) }
