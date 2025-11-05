package main

import (
    "fmt"
    "os"
    "github.com/bytecodealliance/wasmtime-go/v21"
)

func main() {
    
    wasmBytes, err := os.ReadFile("./demo.wasm")
    if err != nil {
        panic(err)
    }

    engine := wasmtime.NewEngine()
    module, err := wasmtime.NewModule(engine, wasmBytes)
    if err != nil {
        panic(err)
    }

    serialized, err := module.Serialize()
    if err != nil {
        panic(err)
    }

    err = os.WriteFile("demo.snapshot", serialized, 0644)
    if err != nil {
        panic(err)
    }

    fmt.Println("✅ Snapshot saved as demo.snapshot")
}
