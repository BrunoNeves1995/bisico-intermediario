package enderecos

import (
	"strings"
)

func TipoDeEndereco(endereco string) string {
	tiposValidos := []string{"Rua", "Avenida", "Estrada", "Rodovia"}

	primeiraFalavaDoEndereco := strings.Split(strings.ToLower(endereco), " ")[0]

	enderecoTemTipoValido := false
	for _, tipo := range tiposValidos {
		if strings.ToLower(tipo) == primeiraFalavaDoEndereco {
			enderecoTemTipoValido = true
		}
	}

	if enderecoTemTipoValido {
		return strings.ToUpper(primeiraFalavaDoEndereco[:1]) + primeiraFalavaDoEndereco[1:]
	}

	return "Tipo Invalido"
}
