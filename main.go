package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"sync"
	"time"
)

// Estrutura para dados da API
type CryptoData map[string]map[string]float64

// Função para buscar preços das criptos
func fetchCryptoPrice(wg *sync.WaitGroup, ch chan CryptoData, coins []string) {
	defer wg.Done()
	coinList := ""
	for i, coin := range coins {
		if i != 0 {
			coinList += ","
		}
		coinList += coin
	}
	url := fmt.Sprintf("https://api.coingecko.com/api/v3/simple/price?ids=%s&vs_currencies=usd", coinList)
	resp, err := http.Get(url)
	if err != nil {
		ch <- nil
		return
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	var data CryptoData
	json.Unmarshal(body, &data)
	ch <- data
}

// Função para desenhar barra de progresso colorida
func animateProgressBar(label string, value float64, max float64, colorCode string) {
	totalBars := 30
	filledBars := int((value / max) * float64(totalBars))
	if filledBars > totalBars {
		filledBars = totalBars
	}
	fmt.Printf("%s: %s[", label, colorCode)
	for i := 0; i < totalBars; i++ {
		if i < filledBars {
			fmt.Print("█")
		} else {
			fmt.Print(" ")
		}
	}
	fmt.Printf("] $%.2f\033[0m\n", value) // Reset da cor
}

func main() {
	coins := []string{"bitcoin", "ethereum", "dogecoin", "litecoin"}
	maxValues := map[string]float64{
		"bitcoin":  100000,
		"ethereum": 5000,
		"dogecoin": 1,
		"litecoin": 500,
	}
	colors := map[string]string{
		"bitcoin":  "\033[33m", // amarelo
		"ethereum": "\033[35m", // magenta
		"dogecoin": "\033[36m", // ciano
		"litecoin": "\033[32m", // verde
	}

	fmt.Println("🚀 Dashboard Cripto GoLang - Atualização em tempo real 🚀\n")

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		var wg sync.WaitGroup
		ch := make(chan CryptoData, 1)
		wg.Add(1)
		go fetchCryptoPrice(&wg, ch, coins)
		wg.Wait()
		data := <-ch
		if data == nil {
			fmt.Println("Erro ao buscar dados da API. Tentando novamente...")
			continue
		}

		fmt.Print("\033[H\033[2J") // Limpa o terminal
		fmt.Println("🚀 Dashboard Cripto GoLang - Atualização a cada 5s\n")
		for _, coin := range coins {
			price := data[coin]["usd"]
			animateProgressBar(coin, price, maxValues[coin], colors[coin])
		}
		fmt.Println("\n🔄 Atualizando em tempo real...")
	}
}
