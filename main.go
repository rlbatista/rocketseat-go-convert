package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type JsonDB struct {
	Base  string
	Date  string
	Rates map[string]float64
}

func main() {
	if len(os.Args) != 3 {
		fmt.Printf("Modo de usar: %s <valor> <moeda>\n", os.Args[0])
		return
	}

	convertMe, err := strconv.ParseFloat(os.Args[1], 64)
	if err != nil {
		fmt.Printf("%s não é um valor válido para conversão\n", os.Args[1])
		return
	}

	destCoin := strings.ToUpper(os.Args[2])

	db, err := createDb()
	if err != nil {
		fmt.Printf("%s\n", err)
		return
	}

	factor, ok := db.Rates[destCoin]
	if !ok {
		fmt.Printf("%s não possui fator de conversão", destCoin)
	}

	conversion := convertMe * factor

	fmt.Printf("%.2f BRL em %s = %.2f\n", convertMe, destCoin, conversion)
}

func createDb() (JsonDB, error) {
	file, err := os.Open("tabela-taxas.json")
	if err != nil {
		return JsonDB{}, fmt.Errorf("Houve um erro ao abrir o arquivo com a tabela de taxas: %s", err)
	}
	defer file.Close()

	fileAsByteArray, err := io.ReadAll(file)
	if err != nil {
		return JsonDB{}, fmt.Errorf("Erro ao converter arquivo de taxas: %s", err)
	}

	var jsonDB JsonDB
	json.Unmarshal(fileAsByteArray, &jsonDB)
	return jsonDB, nil
}
