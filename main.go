package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func main(){
	tickers := []string{"MSFT", "IBM", "GE", "UNP", "COST", "MCD", "V", "WMT", "DIS", "MMM"}

	out , err := os.Create("stocks.csv")
	if err != nil {
		log.Fatal("create csv",err)
	}
	defer out.Close()

	w := csv.NewWriter(out)
	defer w.Flush()

	if err := w.Write([]string{"company","price","change"}) ; err != nil {
		log.Fatal("write header:",err)
	}


	client := &http.Client{Timeout: 15 *time.Second}

	for _,t := range tickers{
		sym := strings.ToLower(t) + ".us"
		url := "https://stooq.com/q/d/l/?s=" + sym + "&i=d"

		req,_ := http.NewRequest(http.MethodGet,url,nil)
		req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; GoFetcher/1.0)")
		resp,err :=client.Do(req)
		if err != nil{
			log.Printf("%s: request error: %s",t,resp.Status)
			resp.Body.Close()
			continue
		}
		if resp.StatusCode != http.StatusOK {
			log.Printf("%s: unexpected status: %s", t, resp.Status)
			resp.Body.Close()
			continue
		}

		r := csv.NewReader(resp.Body)
		rows, err := r.ReadAll()
		resp.Body.Close()
		if err != nil || len(rows) < 3 { // header + как минимум 2 строки данных
			log.Printf("%s: not enough data", t)
			continue
		}

		// Последние две строки — последние два дня
		last := rows[len(rows)-1]
		prev := rows[len(rows)-2]

		price, err1 := atof(last[4]) // Close
		prevClose, err2 := atof(prev[4])
		if err1 != nil || err2 != nil || prevClose == 0 {
			log.Printf("%s: bad numbers", t)
			continue
		}

		changePct := (price - prevClose) / prevClose * 100.0

		rec := []string{
			t,                              // company: используем тикер
			fmt.Sprintf("%.2f", price),     // price: close последнего дня
			fmt.Sprintf("%.2f%%", changePct), // change: % к предыдущему дню
		}
		if err := w.Write(rec); err != nil {
			log.Printf("%s: write csv error: %v", t, err)
		}

		fmt.Printf("%-6s  %-10s  %-8s\n", rec[0], rec[1], rec[2])
	}

	fmt.Println("Готово: stocks.csv")
}

func atof(s string) (float64, error) {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, fmt.Errorf("bad float")
	}
	return f, nil
}
