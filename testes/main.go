package main

import (
	"fmt"
	enderecos "testes/endereco"
)

func main() {
	tiposEndereco := enderecos.TipoDeEndereco("Avenida Paulista")
	fmt.Println(tiposEndereco)
}
