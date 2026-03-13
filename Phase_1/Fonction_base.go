package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Depense struct {
	Nom       string
	Montant   float64
	Categorie string
}

var depenses []Depense

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		afficherMenu()
		scanner.Scan()
		choix := scanner.Text()

		switch choix {
		case "1":
			ajouterDepense(scanner)
		case "2":
			afficherDepenses()
		case "3":
			calculerTotal()
		case "4":
			filtrerParCategorie(scanner)
		case "5":
			trouverMaximum()
		case "6":
			fmt.Println("\n👋 Au revoir !")
			return
		default:
			fmt.Println("\n❌ Choix invalide, veuillez réessayer.")
		}
	}
}

func afficherMenu() {
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("💰 GESTIONNAIRE DE DÉPENSES")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println("1. ➕ Ajouter une dépense")
	fmt.Println("2. 📋 Lister toutes les dépenses")
	fmt.Println("3. 🧮 Calculer le total des dépenses")
	fmt.Println("4. 🔍 Filtrer par catégorie")
	fmt.Println("5. 📊 Trouver la dépense la plus élevée")
	fmt.Println("6. 🚪 Quitter")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Print("Votre choix : ")
}

func ajouterDepense(scanner *bufio.Scanner) {
	fmt.Println("\n➕ AJOUTER UNE DÉPENSE")
	fmt.Println(strings.Repeat("-", 50))

	// Nom de la dépense
	fmt.Print("Nom de la dépense : ")
	scanner.Scan()
	nom := scanner.Text()

	if strings.TrimSpace(nom) == "" {
		fmt.Println("❌ Le nom ne peut pas être vide.")
		return
	}

	// Montant
	fmt.Print("Montant (€) : ")
	scanner.Scan()
	montantStr := scanner.Text()

	montant, err := strconv.ParseFloat(montantStr, 64)
	if err != nil || montant <= 0 {
		fmt.Println("❌ Montant invalide. Veuillez entrer un nombre positif.")
		return
	}

	// Catégorie
	fmt.Println("\nCatégories disponibles :")
	fmt.Println("  - alimentation")
	fmt.Println("  - transport")
	fmt.Println("  - loisirs")
	fmt.Println("  - santé")
	fmt.Println("  - logement")
	fmt.Println("  - autre")
	fmt.Print("Catégorie : ")
	scanner.Scan()
	categorie := strings.ToLower(strings.TrimSpace(scanner.Text()))

	if categorie == "" {
		categorie = "autre"
	}

	// Ajout de la dépense
	depense := Depense{
		Nom:       nom,
		Montant:   montant,
		Categorie: categorie,
	}

	depenses = append(depenses, depense)
	fmt.Printf("\n✅ Dépense '%s' ajoutée avec succès ! (%.2f€)\n", nom, montant)
}

func afficherDepenses() {
	fmt.Println("\n📋 LISTE DES DÉPENSES")
	fmt.Println(strings.Repeat("-", 50))

	if len(depenses) == 0 {
		fmt.Println("Aucune dépense enregistrée.")
		return
	}

	fmt.Printf("%-20s %-15s %-15s\n", "NOM", "MONTANT", "CATÉGORIE")
	fmt.Println(strings.Repeat("-", 50))

	for i, depense := range depenses {
		fmt.Printf("%d. %-20s %.2f€ %15s %s\n", 
			i+1, 
			depense.Nom, 
			depense.Montant, 
			"", 
			depense.Categorie)
	}

	fmt.Println(strings.Repeat("-", 50))
	fmt.Printf("Total : %d dépense(s)\n", len(depenses))
}

func calculerTotal() {
	fmt.Println("\n🧮 TOTAL DES DÉPENSES")
	fmt.Println(strings.Repeat("-", 50))

	if len(depenses) == 0 {
		fmt.Println("Aucune dépense enregistrée.")
		return
	}

	total := 0.0
	for _, depense := range depenses {
		total += depense.Montant
	}

	fmt.Printf("💶 Total général : %.2f€\n", total)
	fmt.Printf("📊 Nombre de dépenses : %d\n", len(depenses))
	fmt.Printf("📈 Moyenne par dépense : %.2f€\n", total/float64(len(depenses)))
}

func filtrerParCategorie(scanner *bufio.Scanner) {
	fmt.Println("\n🔍 FILTRER PAR CATÉGORIE")
	fmt.Println(strings.Repeat("-", 50))

	if len(depenses) == 0 {
		fmt.Println("Aucune dépense enregistrée.")
		return
	}

	fmt.Print("Entrez la catégorie : ")
	scanner.Scan()
	categorie := strings.ToLower(strings.TrimSpace(scanner.Text()))

	if categorie == "" {
		fmt.Println("❌ Catégorie invalide.")
		return
	}

	fmt.Printf("\nDépenses dans la catégorie '%s' :\n", categorie)
	fmt.Println(strings.Repeat("-", 50))

	total := 0.0
	count := 0

	for _, depense := range depenses {
		if strings.ToLower(depense.Categorie) == categorie {
			fmt.Printf("- %-25s %.2f€\n", depense.Nom, depense.Montant)
			total += depense.Montant
			count++
		}
	}

	if count == 0 {
		fmt.Printf("Aucune dépense trouvée pour la catégorie '%s'.\n", categorie)
	} else {
		fmt.Println(strings.Repeat("-", 50))
		fmt.Printf("Total pour '%s' : %.2f€ (%d dépense(s))\n", categorie, total, count)
	}
}

func trouverMaximum() {
	fmt.Println("\n📊 DÉPENSE LA PLUS ÉLEVÉE")
	fmt.Println(strings.Repeat("-", 50))

	if len(depenses) == 0 {
		fmt.Println("Aucune dépense enregistrée.")
		return
	}

	max := depenses[0]

	for _, depense := range depenses {
		if depense.Montant > max.Montant {
			max = depense
		}
	}

	fmt.Printf("🏆 Dépense la plus élevée :\n")
	fmt.Printf("   Nom       : %s\n", max.Nom)
	fmt.Printf("   Montant   : %.2f€\n", max.Montant)
	fmt.Printf("   Catégorie : %s\n", max.Categorie)
}

