package main

import "fmt"

func main() {
	var etat int8
	fmt.Print("si la machine est en etat taper 1 et si elle est en arret taper 0")
	fmt.Scan(etat)
	if etat == 0 {
		fmt.Println("la machine doit être arrêtée pour maintenance.")
	} else {
		fmt.Println("la machine peut continuer à fonctionner")
	}
}
