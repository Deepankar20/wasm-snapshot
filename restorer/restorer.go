package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/bytecodealliance/wasmtime-go/v21"
)

func main() {
	data, err := os.ReadFile("../snapshot_data/demo.snapshot")
	if err != nil {
		panic(err)
	}

	engine := wasmtime.NewEngine()

	module, err := wasmtime.NewModuleDeserialize(engine, data)
	if err != nil {
		panic(err)
	}

	store := wasmtime.NewStore(engine)
	linker := wasmtime.NewLinker(engine)
	linker.DefineWasi()

	wasiConfig := wasmtime.NewWasiConfig()
	wasiConfig.InheritStdout()
	wasiConfig.InheritStdin()
	wasiConfig.InheritStderr()
	store.SetWasi(wasiConfig)

	instance, err := linker.Instantiate(store, module)
	if err != nil {
		panic(err)
	}

	start := instance.GetFunc(store, "_start")
	if start == nil {
		panic("No _start function found in module")
	}

	_, err = start.Call(store)
	if err != nil {
		if strings.Contains(err.Error(), "exit status 0") {
			fmt.Println("✅ Module exited successfully with code 0")
			os.Exit(0)
		} else {
			fmt.Fprintf(os.Stderr, "Error running module: %v\n", err)
			os.Exit(1)
		}
	} else {
		fmt.Println("Module executed successfully without exit")
		os.Exit(0)
	}

}
