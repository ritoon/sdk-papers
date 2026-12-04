package papers

import "encoding/json"

// Les DTO V3 sont une projection des champs vérifiés dans la documentation 3.0.1.
// Les enrichissements non projetés restent en JSON brut ; Response.RawBody
// conserve toujours la réponse complète. Les dates conservent le format distant.

type ActivityV3 struct {
	Code               *string `json:"code,omitempty"`
	Libelle            *string `json:"libelle,omitempty"`
	Classification     *string `json:"classification,omitempty"`
	DomaineActivite    *string `json:"domaine_activite,omitempty"`
	ActivitePrincipale *bool   `json:"activite_principale,omitempty"`
}

type LegalFormV3 struct {
	Code         *string `json:"code,omitempty"`
	Libelle      *string `json:"libelle,omitempty"`
	CodeIso20275 *string `json:"code_iso_20275,omitempty"`
}

type CoordinatesV3 struct {
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
}

type AddressV3 struct {
	Ligne1          *string        `json:"ligne_1,omitempty"`
	Ligne2          *string        `json:"ligne_2,omitempty"`
	CodePostal      *string        `json:"code_postal,omitempty"`
	Ville           *string        `json:"ville,omitempty"`
	CodeVille       *string        `json:"code_ville,omitempty"`
	Departement     *string        `json:"departement,omitempty"`
	CodeDepartement *string        `json:"code_departement,omitempty"`
	Region          *string        `json:"region,omitempty"`
	CodeRegion      *string        `json:"code_region,omitempty"`
	Pays            *string        `json:"pays,omitempty"`
	CodePays        *string        `json:"code_pays,omitempty"`
	Coordonnees     *CoordinatesV3 `json:"coordonnees,omitempty"`
}

type EstablishmentV3 struct {
	Numero          *string      `json:"numero,omitempty"`
	Nom             *string      `json:"nom,omitempty"`
	NomsSecondaires []string     `json:"noms_secondaires,omitempty"`
	Sigle           *string      `json:"sigle,omitempty"`
	Activites       []ActivityV3 `json:"activites,omitempty"`
	ActivitesNace   []ActivityV3 `json:"activites_nace,omitempty"`
	DateCreation    *string      `json:"date_creation,omitempty"`
	Statut          *string      `json:"statut,omitempty"`
	DateCessation   *string      `json:"date_cessation,omitempty"`
	Adresse         *AddressV3   `json:"adresse,omitempty"`
}

type VATValidityV3 struct {
	Statut           *string `json:"statut,omitempty"`
	DateVerification *string `json:"date_verification,omitempty"`
}

type VATNumberV3 struct {
	Numero   *string        `json:"numero,omitempty"`
	Validite *VATValidityV3 `json:"validite,omitempty"`
}

type AmountV3 struct {
	Valeur *float64 `json:"valeur,omitempty"`
	Devise *string  `json:"devise,omitempty"`
}

type WorkforceV3 struct {
	Valeur *float64 `json:"valeur,omitempty"`
	Code   *string  `json:"code,omitempty"`
	Min    *float64 `json:"min,omitempty"`
	Max    *float64 `json:"max,omitempty"`
	Date   *string  `json:"date,omitempty"`
}

type LegalSituationV3 struct {
	Code           *string `json:"code,omitempty"`
	Libelle        *string `json:"libelle,omitempty"`
	CodePappers    *string `json:"code_pappers,omitempty"`
	LibellePappers *string `json:"libelle_pappers,omitempty"`
}

type FinancialYearEndV3 struct {
	Jour               *int64  `json:"jour,omitempty"`
	Mois               *int64  `json:"mois,omitempty"`
	DateExceptionnelle *string `json:"date_exceptionnelle,omitempty"`
}

type NationalityV3 struct {
	Code    *string `json:"code,omitempty"`
	Libelle *string `json:"libelle,omitempty"`
}

type PersonV3 struct {
	Nom                 *string         `json:"nom,omitempty"`
	Prenoms             []string        `json:"prenoms,omitempty"`
	NomUsage            *string         `json:"nom_usage,omitempty"`
	Sexe                *string         `json:"sexe,omitempty"`
	DateNaissance       *string         `json:"date_naissance,omitempty"`
	DateNaissanceFormat *string         `json:"date_naissance_format,omitempty"`
	Nationalites        []NationalityV3 `json:"nationalites,omitempty"`
	LieuNaissance       *AddressV3      `json:"lieu_naissance,omitempty"`
	Adresse             *AddressV3      `json:"adresse,omitempty"`
}

type CompanyIdentityV3 struct {
	NumeroEntreprise *string `json:"numero_entreprise,omitempty"`
	CodePays         *string `json:"code_pays,omitempty"`
	NomEntreprise    *string `json:"nom_entreprise,omitempty"`
}

type OfficerFunctionV3 struct {
	Code      *string `json:"code,omitempty"`
	Libelle   *string `json:"libelle,omitempty"`
	DateDebut *string `json:"date_debut,omitempty"`
	DateFin   *string `json:"date_fin,omitempty"`
}

type OfficerV3 struct {
	Nom                          *string             `json:"nom,omitempty"`
	TypePersonne                 *string             `json:"type_personne,omitempty"`
	PersonnePhysique             *PersonV3           `json:"personne_physique,omitempty"`
	PersonneMorale               *CompanyIdentityV3  `json:"personne_morale,omitempty"`
	Fonctions                    []OfficerFunctionV3 `json:"fonctions,omitempty"`
	Statut                       *string             `json:"statut,omitempty"`
	Sanctions                    json.RawMessage     `json:"sanctions,omitempty"`
	PersonnePolitiquementExposee json.RawMessage     `json:"personne_politiquement_exposee,omitempty"`
}

type CompanyV3 struct {
	NumeroEntreprise             *string                        `json:"numero_entreprise,omitempty"`
	CodePays                     *string                        `json:"code_pays,omitempty"`
	NomEntreprise                *string                        `json:"nom_entreprise,omitempty"`
	Euid                         *string                        `json:"euid,omitempty"`
	Nif                          *string                        `json:"nif,omitempty"`
	NomsSecondaires              []string                       `json:"noms_secondaires,omitempty"`
	Sigle                        *string                        `json:"sigle,omitempty"`
	NumerosTva                   []VATNumberV3                  `json:"numeros_tva,omitempty"`
	FormeJuridique               *LegalFormV3                   `json:"forme_juridique,omitempty"`
	TypePersonne                 *string                        `json:"type_personne,omitempty"`
	DetailsPersonnePhysique      *PersonV3                      `json:"details_personne_physique,omitempty"`
	SituationJuridique           *LegalSituationV3              `json:"situation_juridique,omitempty"`
	Activites                    []ActivityV3                   `json:"activites,omitempty"`
	ActivitesNace                []ActivityV3                   `json:"activites_nace,omitempty"`
	ObjetSocial                  *string                        `json:"objet_social,omitempty"`
	DateCreation                 *string                        `json:"date_creation,omitempty"`
	Statut                       *string                        `json:"statut,omitempty"`
	DateCessation                *string                        `json:"date_cessation,omitempty"`
	Effectif                     *WorkforceV3                   `json:"effectif,omitempty"`
	CapitalSocial                *AmountV3                      `json:"capital_social,omitempty"`
	Siege                        *EstablishmentV3               `json:"siege,omitempty"`
	ClotureExercice              *FinancialYearEndV3            `json:"cloture_exercice,omitempty"`
	Dirigeants                   *CollectionV3[OfficerV3]       `json:"dirigeants,omitempty"`
	Etablissements               *CollectionV3[EstablishmentV3] `json:"etablissements,omitempty"`
	BeneficiairesEffectifs       json.RawMessage                `json:"beneficiaires_effectifs,omitempty"`
	Actionnaires                 json.RawMessage                `json:"actionnaires,omitempty"`
	Comptes                      json.RawMessage                `json:"comptes,omitempty"`
	Documents                    json.RawMessage                `json:"documents,omitempty"`
	Publications                 json.RawMessage                `json:"publications,omitempty"`
	Contacts                     json.RawMessage                `json:"contacts,omitempty"`
	Scoring                      json.RawMessage                `json:"scoring,omitempty"`
	Sanctions                    json.RawMessage                `json:"sanctions,omitempty"`
	PersonnePolitiquementExposee json.RawMessage                `json:"personne_politiquement_exposee,omitempty"`
	EntreprisesDirigees          json.RawMessage                `json:"entreprises_dirigees,omitempty"`
	Filiales                     json.RawMessage                `json:"filiales,omitempty"`
	InscriptionsRegistre         json.RawMessage                `json:"inscriptions_registre,omitempty"`
	ContentieuxJuridiques        json.RawMessage                `json:"contentieux_juridiques,omitempty"`
	ProceduresCollectives        json.RawMessage                `json:"procedures_collectives,omitempty"`
}

type CompanySummaryV3 struct {
	NumeroEntreprise *string          `json:"numero_entreprise,omitempty"`
	CodePays         *string          `json:"code_pays,omitempty"`
	NomEntreprise    *string          `json:"nom_entreprise,omitempty"`
	TypePersonne     *string          `json:"type_personne,omitempty"`
	FormeJuridique   *LegalFormV3     `json:"forme_juridique,omitempty"`
	Activites        []ActivityV3     `json:"activites,omitempty"`
	ActivitesNace    []ActivityV3     `json:"activites_nace,omitempty"`
	DateCreation     *string          `json:"date_creation,omitempty"`
	DateCessation    *string          `json:"date_cessation,omitempty"`
	Statut           *string          `json:"statut,omitempty"`
	Siege            *EstablishmentV3 `json:"siege,omitempty"`
}

// CollectionV3 est une collection incluse explicitement dans une fiche.
type CollectionV3[T any] struct {
	Resultats []T    `json:"resultats"`
	Total     *int64 `json:"total"`
}

// PageV3 ne déclenche jamais automatiquement la requête suivante.
type PageV3[T any] struct {
	Resultats []T    `json:"resultats"`
	Page      *int64 `json:"page"`
	ParPage   *int64 `json:"par_page"`
	Total     *int64 `json:"total"`
}
type SearchCompaniesV3 struct {
	Resultats      []CompanySummaryV3 `json:"resultats"`
	Page           *int64             `json:"page"`
	ParPage        *int64             `json:"par_page"`
	Total          *int64             `json:"total"`
	CurseurSuivant *string            `json:"curseur_suivant"`
}
type SuggestionV3 struct {
	CompanySummaryV3
	// Mention peut contenir des balises <em> ; ne pas l'insérer comme HTML non filtré.
	Mention *string `json:"mention"`
}
type SuggestionsV3 struct {
	Resultats []SuggestionV3 `json:"resultats"`
}
