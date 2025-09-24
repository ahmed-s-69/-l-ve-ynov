package main

import "fmt"

func main() {
	var prix int
	var somme int
	fmt.Print("Entrez le prit de l'objet : ")
	fmt.Scan(&prix)
	fmt.Print("Entrez la somme donner :")
	fmt.Scan(&somme)
	if somme < prix {
		fmt.Println("il manque:", somme-prix)
	}
	if prix < somme {
		fmt.Println("votre monnaie est :", prix-somme)
	}
	fmt.Println("la somme donner correspond bien au prix")
}
