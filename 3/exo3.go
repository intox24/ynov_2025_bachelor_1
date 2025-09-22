package main

import "fmt"

var produitSomme float32
var sommeDonnee float32

func main() {
	produitSomme = 45.5
	sommeDonnee = 48.8
	if produitSomme > sommeDonnee {
		fmt.Println("Le client vous doit", produitSomme-sommeDonnee)
	} else if produitSomme < sommeDonnee {
		fmt.Println("Le magasin vous doit", sommeDonnee-produitSomme)
	} else {
		fmt.Println("Au revoir")
	}
}
