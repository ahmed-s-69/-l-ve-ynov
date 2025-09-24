package main

import "fmt"

func main() {
	var matin, apresMidi float64
	fmt.Print("Température du matin : ")
	fmt.Scan(&matin)
	fmt.Print("Température de l'après-midi : ")
	fmt.Scan(&apresMidi)

	min := matin
	max := apresMidi
	if apresMidi < matin {
		min = apresMidi
		max = matin
	}

	fmt.Println("Température minimale :", min)
	fmt.Println("Température maximale :", max)
}
