package main

import (
	"github.com/zachdehooge/Med-Pipeline/Backend"
)

// Start in this order - Backend -> Middleware -> Consumer

func main() {
	Backend.BackendStart()
}
