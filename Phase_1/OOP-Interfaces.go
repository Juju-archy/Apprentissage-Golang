package main

import (
	"errors"
	"fmt"
	"strings"
)

// Interface que tous les comptes doivent implémenter
type CompteBancaire interface {
	Deposer(montant float64)
	Retirer(montant float64) error
	AfficherSolde()
	ObtenirSolde() float64
}

// ========================================
// STRUCT : Compte Courant
// ========================================
type CompteCourant struct {
	Titulaire         string
	Solde             float64
	DecouvertAutorise float64
}

// METHOD avec POINTER : modifie le struct original
func (c *CompteCourant) Deposer(montant float64) {
	if montant <= 0 {
		fmt.Println("❌ Montant invalide")
		return
	}
	c.Solde += montant
	fmt.Printf("✅ Dépôt de %.2f€ effectué\n", montant)
}

// METHOD qui retourne une erreur
func (c *CompteCourant) Retirer(montant float64) error {
	if montant <= 0 {
		return errors.New("montant invalide")
	}

	// Vérifie si le retrait dépasse le découvert autorisé
	if c.Solde-montant < -c.DecouvertAutorise {
		return errors.New("découvert dépassé")
	}

	c.Solde -= montant
	fmt.Printf("💸 Retrait de %.2f€ effectué\n", montant)
	return nil
}

func (c *CompteCourant) AfficherSolde() {
	symbole := "💚"
	if c.Solde < 0 {
		symbole = "🔴"
	}
	fmt.Printf("%s Compte Courant de %s : %.2f€", symbole, c.Titulaire, c.Solde)
	if c.Solde < 0 {
		fmt.Printf(" (découvert autorisé: %.2f€)", c.DecouvertAutorise)
	}
	fmt.Println()
}

func (c *CompteCourant) ObtenirSolde() float64 {
	return c.Solde
}

// ========================================
// STRUCT : Compte Épargne
// ========================================
type CompteEpargne struct {
	Titulaire   string
	Solde       float64
	TauxInteret float64 // 0.02 = 2%
}

func (c *CompteEpargne) Deposer(montant float64) {
	if montant <= 0 {
		fmt.Println("❌ Montant invalide")
		return
	}
	c.Solde += montant
	fmt.Printf("✅ Dépôt de %.2f€ effectué\n", montant)
}

func (c *CompteEpargne) Retirer(montant float64) error {
	if montant <= 0 {
		return errors.New("montant invalide")
	}

	// Compte épargne : JAMAIS de solde négatif
	if c.Solde-montant < 0 {
		return errors.New("solde insuffisant (pas de découvert autorisé)")
	}

	c.Solde -= montant
	fmt.Printf("💸 Retrait de %.2f€ effectué\n", montant)
	return nil
}

func (c *CompteEpargne) AfficherSolde() {
	fmt.Printf("💰 Compte Épargne de %s : %.2f€ (taux: %.1f%%)\n",
		c.Titulaire, c.Solde, c.TauxInteret*100)
}

func (c *CompteEpargne) ObtenirSolde() float64 {
	return c.Solde
}

// METHOD spécifique au compte épargne
func (c *CompteEpargne) CalculerInterets() {
	interets := c.Solde * c.TauxInteret
	c.Solde += interets
	fmt.Printf("📈 Intérêts calculés : +%.2f€\n", interets)
}

// ========================================
// FONCTION utilisant l'INTERFACE
// ========================================
// Accepte n'importe quel type qui implémente CompteBancaire
func effectuerVirement(source CompteBancaire, destination CompteBancaire, montant float64) error {
	fmt.Printf("\n💱 Virement de %.2f€...\n", montant)

	// Tente de retirer de la source
	err := source.Retirer(montant)
	if err != nil {
		return fmt.Errorf("virement échoué: %v", err)
	}

	// Dépose dans la destination
	destination.Deposer(montant)

	fmt.Println("✅ Virement effectué avec succès !")
	return nil
}

// Fonction qui affiche tous les comptes (polymorphisme)
func afficherTousLesComptes(comptes []CompteBancaire) {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("📊 RÉCAPITULATIF DES COMPTES")
	fmt.Println(strings.Repeat("=", 60))

	totalGeneral := 0.0
	for i, compte := range comptes {
		fmt.Printf("%d. ", i+1)
		compte.AfficherSolde()
		totalGeneral += compte.ObtenirSolde()
	}

	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("💼 Total général : %.2f€\n", totalGeneral)
	fmt.Println(strings.Repeat("=", 60))
}

// ========================================
// MAIN : Tests
// ========================================
func main() {
	fmt.Println("🏦 SYSTÈME DE GESTION BANCAIRE")
	fmt.Println(strings.Repeat("=", 60))

	// 1️⃣ Créer un compte courant avec découvert de 200€
	fmt.Println("\n1️⃣ Création des comptes...")
	compteCourant := &CompteCourant{
		Titulaire:         "Alice",
		Solde:             1000,
		DecouvertAutorise: 200,
	}

	// 2️⃣ Créer un compte épargne avec taux de 2%
	compteEpargne := &CompteEpargne{
		Titulaire:   "Bob",
		Solde:       1000,
		TauxInteret: 0.02,
	}

	compteCourant.AfficherSolde()
	compteEpargne.AfficherSolde()

	// 3️⃣ Test de dépôt
	fmt.Println("\n2️⃣ Test de dépôt...")
	compteCourant.Deposer(500)
	compteCourant.AfficherSolde()

	// 4️⃣ Test de retrait sur compte courant (avec découvert)
	fmt.Println("\n3️⃣ Retrait de 1700€ sur compte courant...")
	err := compteCourant.Retirer(1700)
	if err != nil {
		fmt.Printf("❌ Erreur : %v\n", err)
	} else {
		compteCourant.AfficherSolde()
	}

	// 5️⃣ Test de retrait sur compte épargne (sans découvert)
	fmt.Println("\n4️⃣ Retrait de 1100€ sur compte épargne...")
	err = compteEpargne.Retirer(1100)
	if err != nil {
		fmt.Printf("❌ Erreur : %v\n", err)
	}
	compteEpargne.AfficherSolde()

	// 6️⃣ Calcul des intérêts
	fmt.Println("\n5️⃣ Calcul des intérêts sur compte épargne...")
	compteEpargne.CalculerInterets()
	compteEpargne.AfficherSolde()

	// 7️⃣ Virement entre comptes (utilise l'INTERFACE)
	err = effectuerVirement(compteCourant, compteEpargne, 50)
	if err != nil {
		fmt.Printf("❌ %v\n", err)
	}

	// 8️⃣ Slice d'interfaces (polymorphisme)
	fmt.Println("\n6️⃣ Utilisation du polymorphisme...")
	tousLesComptes := []CompteBancaire{
		compteCourant,
		compteEpargne,
	}

	afficherTousLesComptes(tousLesComptes)

	// 9️⃣ Démonstration : pourquoi les pointers sont importants
	fmt.Println("\n7️⃣ Démonstration POINTER vs VALEUR")
	fmt.Println(strings.Repeat("-", 60))

	// Test avec un nouveau compte
	compteTest := CompteCourant{
		Titulaire:         "Charlie",
		Solde:             100,
		DecouvertAutorise: 50,
	}

	fmt.Printf("Solde initial : %.2f€\n", compteTest.Solde)

	// Passage par valeur (copie)
	modifierParValeur(compteTest)
	fmt.Printf("Après modifierParValeur : %.2f€ (pas modifié !)\n", compteTest.Solde)

	// Passage par pointer (référence)
	modifierParPointer(&compteTest)
	fmt.Printf("Après modifierParPointer : %.2f€ (modifié !)\n", compteTest.Solde)
}

// ========================================
// BONUS : Démonstration pointer vs valeur
// ========================================
func modifierParValeur(c CompteCourant) {
	c.Solde += 100 // Modifie la COPIE
	fmt.Println("  → Dans la fonction (valeur) : solde temporaire = ", c.Solde)
}

func modifierParPointer(c *CompteCourant) {
	c.Solde += 100 // Modifie l'ORIGINAL
	fmt.Println("  → Dans la fonction (pointer) : solde modifié = ", c.Solde)
}
