package main

import (
	"fmt"
	"slices"
	"strings"
	"strconv"
	"regexp"
	"math"
)

func main() {

	fmt.Println("Welcome to Phinary!\n")
	
	fmt.Println("Available options: decode/encode/exit.")
	var option string
        fmt.Println("Choice: ")
        fmt.Scan(&option)

	switch option {

		case string("encode"):

			var flg string
			fmt.Println("Max: 1/0 (if ignore, then 1)? ")
                        fmt.Scanln(&flg)
			if flg != "1" && flg != "0" { flg = "1" }

			var n string = ""
			fmt.Println("Single Non-Negative Decimal (works until ~6000000; the Separator will be a Comma): ") // Not a Cap: it needs to be SOMEHOW fixed at least upto Int32 Limit. Probably would consider Researching of "math/big" though.
                        fmt.Scan(&n)
			N, err := strconv.Atoi(n)
			if err != nil {

				fmt.Println("Got non-Number, expected Number!")
				main()

			}

			if N < 0 { 

				fmt.Println("Got Negative, expected Non-Negative!")
				main()

			} else { encode(N, flg) }

		case string("decode"):

			var x string = ""
			fmt.Println("Single Phinary: ")
			fmt.Scan(&x)

			// Tired of Trying to find the Solution to include "soloness" of either Comma or Point by the Way.
			phigits := regexp.MustCompile("[^01,.]")
			fnd := phigits.FindAllString(x, -1)

			if fnd == nil {

				i := strings.Count(x, ",")
				j := strings.Count(x, ".")

				// Logical XOR as The Condition.
				if (i == 1 || j == 1) && (i != 1 || j != 1) { decode(x)
				} else {

					fmt.Println("Too many Commas/Points, expected either 1 Comma or 1 Point!")
					main()

				}

			} else {

				fmt.Println("Got non-Phinary Number, expected Phinary Number!")
				main()

			}

		case string("exit"):

			fmt.Println("Goodbye! See (You) soon...")
			return

		default:

			fmt.Println("Got invalid Choice!")
			main()

	}

}

func decode(x string) {

	// Make it both Comma- and Point- friendly.
	i := strings.Index(x, ",")
	if i == -1 { i = strings.Index(x, ".") }

	if x != "1" && x != "0" {

		revposx := x[:i] // Digits before Comma/Point, but it is needed to be reversed.
		negx := x[i+1:] // Digits after Comma/Point.

		// The Reversal.
		posx := []rune(revposx)
		for i, j := 0, len(posx)-1; i < j; i, j = i+1, j-1 { posx[i], posx[j] = posx[j], posx[i] }

		// I/O'ing an array for all POWs that should be 1s.
		var pwr []int
		for i := 0; i < len(negx); i++ { if string(negx[i]) == "1" { pwr = append(pwr, -(i+1)) } }
		for i := 0; i < len(string(posx)); i++ { if string(posx[i]) == "1" { pwr = append(pwr, i) } }

		// Collecting the Decimal.
		var phimbr = 0.0
		for i := 0; i < len(pwr); i++ { phimbr += math.Pow(math.Phi, float64(pwr[i])) }

		fmt.Println(strconv.FormatFloat(phimbr, 'f', -1, 64))

	} else { fmt.Println(x) }

	var rpt string
	fmt.Println("Repeat (1/0; if ignore, then 1)? ")
	fmt.Scanln(&rpt)
	if rpt != "1" && rpt != "0" { rpt = "1" }
	if rpt == "1" { main()
	} else { return }

}

func encode(n int, flg string) {

	var pwr []int // Array for all POWs that should be 1s.
	var phimbr = 0.0 // Phinary's shadow decimal that should reach the n.

	// The Solution of "0.30000000000000004"-like Stuff. Personally I hate it so much!
	var prec = 11
	if n > 16 { prec = 23 }
	var PHI = FixFloatPrecision(math.Phi,prec)

	// Before Comma/Point.
	for i := 0; FixFloatPrecision(float64(n),prec) - FixFloatPrecision(phimbr,prec) >= 1; i++ {

		if (FixFloatPrecision(math.Pow(PHI, float64(i)),prec) > FixFloatPrecision(float64(n),prec) - FixFloatPrecision(phimbr,prec)) {

			pwr = append(pwr, i - 1)
			phimbr += FixFloatPrecision(math.Pow(PHI, float64(i - 1)),prec)

			i = 0

		}

	}

	// The Constant Point after which the Program should not care about any Float. Makes Phinary enough accurate though.
	var idc = 1.0244548320770264e-08

	// After Comma/Point.
	for i := 0; FixFloatPrecision(float64(n) - phimbr,prec) > 0 && (FixFloatPrecision(float64(n),prec) - FixFloatPrecision(phimbr,prec) > idc); i-- {

		// The Debug Code that helps find appropriate "idc" Value.
		//fmt.Println("\n",FixFloatPrecision(float64(n),prec) - FixFloatPrecision(phimbr,prec))

		if (FixFloatPrecision(math.Pow(PHI, float64(i)),prec) >= FixFloatPrecision(float64(n),prec) - FixFloatPrecision(phimbr,prec)) && (FixFloatPrecision(math.Pow(PHI, float64(i-1)),prec) <= FixFloatPrecision(float64(n),prec) - FixFloatPrecision(phimbr,prec)) {

			pwr = append(pwr, i - 1)
			phimbr += FixFloatPrecision(math.Pow(PHI, float64(i - 1)),prec)

			i = 0

		}

	}

	// Make minimal-formed phinary.
	var x strings.Builder
	for i := slices.Max(pwr); slices.Min(pwr) <= i; i-- {

		if slices.Contains(pwr, i) { x.WriteString("1")
		} else { x.WriteString("0")}

		if i == 0 { x.WriteString(",") }

	}

	// Make maximal-formed phinary.
	if flg == "1" {

		var X = x.String()
		for {

			if strings.Contains(X, "100") || strings.Contains(X, "10,0") || strings.Contains(X, "1,00") {

				X = strings.ReplaceAll(X, "100", "011")
				X = strings.ReplaceAll(X, "10,0", "01,1")
				X = strings.ReplaceAll(X, "1,00", "0,11")

			} else { break }

			// My observation that if ends on "101", then should be replaced as "01111" for finalizing the maximal-formed phinary.
			if X[len(X)-3:] == "101" { 

				i := strings.LastIndex(X, "101")
				if i != -1 { X = X[:i] + strings.Replace(X[i:], "101", "01111", 1) }

			}

			X = strings.Trim(X, "0")

		}

		fmt.Println(X)

	} else { fmt.Println(x.String()) }

        var rpt string
        fmt.Println("Repeat (1/0; if ignore, then 1)? ")
        fmt.Scanln(&rpt)
	if rpt != "1" && rpt != "0" { rpt = "1" }
        if rpt == "1" { main()
	} else { return }

}

func FixFloatPrecision(num float64, precision int) float64 {

	pow := math.Pow10(precision)
	return math.Round(num*pow) / pow

}
