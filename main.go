package main

import (
	"fmt"

	"example.com/tax-calculator/filemanager"
	"example.com/tax-calculator/prices"
)

func main() {
	taxRates := []float64{0, 0.07, 0.1, 0.15}

	for _, taxRate := range taxRates {
		fm := filemanager.New("prices.txt", fmt.Sprintf("result_%.0f.json", taxRate*100))
		// you can swap the filemanager with cmdmanager if you want to input the prices from the command line
		// cmdm := cmdmanager.New()
		priceJob := prices.NewTaxIncludedPriceJob(fm, taxRate)

		err := priceJob.Process()
		if err != nil {
			fmt.Println("Error processing price job")
			fmt.Println(err)
			return
		}
	}

}
