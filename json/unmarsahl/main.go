package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type Cachorro struct {
	Nome          string `json:"nome"`
	Raca          string `json:"raca"`
	Idade         uint   `json:"idade"`
	NaoVaiMostrar uint   `json:"-"`
}

func main() {

	cJson := `{"nome":"Rex","raca":"Dalmata","idade":3,"NaoVaiMostrar":100}`

	var c Cachorro

	if err := json.Unmarshal([]byte(cJson), &c); err != nil {
		log.Fatal(err)
	}

	fmt.Println(c)

}
