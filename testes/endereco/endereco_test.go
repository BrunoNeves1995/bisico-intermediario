package enderecos

import (
	"testing"
)

type EnderecoTest struct {
	enderecoRecebido string
	enderecoEsperado string
}

func TestTipoDeEndereco(t *testing.T) {
	t.Parallel() // rodar os test todos ao mesmo tempo, tem que colocar em todas
	enderecoDeTests := []EnderecoTest{
		{"Rua ABC", "Rua"},
		{"RUA ABC", "Rua"},
		{"Avenida ABC", "Avenida"},
		{"AVENIDA ABC", "Avenida"},
		{"Rodovia ABC", "Rodovia"},
		{"RODOVIA ABC", "Rodovia"},
		{"Estrada ABC", "Estrada"},
		{"ESTRADA ABC", "Estrada"},
		{"Pracas ABC", "Tipo Invalido"},
		{"", "Tipo Invalido"},
	}

	for _, cenarioTest := range enderecoDeTests {
		tipoDeEnderecoRecebido := TipoDeEndereco(cenarioTest.enderecoRecebido)
		if tipoDeEnderecoRecebido != cenarioTest.enderecoEsperado {
			t.Errorf("O tipo do endereco e diferente do esperado.\nEsperava receber: (%s) mas recebeu: (%s)", cenarioTest.enderecoEsperado, tipoDeEnderecoRecebido)
		}
	}
}
