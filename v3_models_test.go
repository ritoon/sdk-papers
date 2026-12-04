package papers

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type v3ModelInventory struct {
	Models      map[string]map[string]string `json:"models"`
	FieldCounts map[string]int               `json:"field_counts"`
}

func readV3Models(t *testing.T) v3ModelInventory {
	t.Helper()
	data, err := os.ReadFile("api/pappers-v3-response-models.json")
	require.NoError(t, err)
	var inventory v3ModelInventory
	require.NoError(t, json.Unmarshal(data, &inventory))
	return inventory
}

// Match every documented field against the actual public DTO, including nested
// arrays and anonymous embedded fields. A RawMessage, map or interface is not a
// typed implementation of a documented object and must fail this check.
func checkV3Model(t *testing.T, models map[string]map[string]string, schema string, typ reflect.Type) int {
	t.Helper()
	schema = strings.TrimSuffix(schema, "?")
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	if strings.HasPrefix(schema, "[]") {
		require.Equal(t, reflect.Slice, typ.Kind(), schema)
		return checkV3Model(t, models, schema[2:], typ.Elem())
	}
	switch schema {
	case "string":
		require.Equal(t, reflect.String, typ.Kind())
		return 0
	case "boolean":
		require.Equal(t, reflect.Bool, typ.Kind())
		return 0
	case "integer":
		require.Contains(t, []reflect.Kind{reflect.Int, reflect.Int64}, typ.Kind())
		return 0
	case "number":
		require.Equal(t, reflect.Float64, typ.Kind())
		return 0
	}
	fields, ok := models[schema]
	require.True(t, ok, "unknown model %s", schema)
	require.Equal(t, reflect.Struct, typ.Kind(), schema)
	available := map[string]reflect.Type{}
	var collect func(reflect.Type)
	collect = func(st reflect.Type) {
		for i := 0; i < st.NumField(); i++ {
			f := st.Field(i)
			if f.Anonymous {
				collect(f.Type)
				continue
			}
			available[strings.Split(f.Tag.Get("json"), ",")[0]] = f.Type
		}
	}
	collect(typ)
	count := len(fields)
	for field, nested := range fields {
		ft, ok := available[field]
		require.True(t, ok, "%s.%s absent", schema, field)
		count += checkV3Model(t, models, nested, ft)
	}
	return count
}

func fixtureV3Model(models map[string]map[string]string, schema string, zero bool) any {
	schema = strings.TrimSuffix(schema, "?")
	if strings.HasPrefix(schema, "[]") {
		return []any{fixtureV3Model(models, schema[2:], zero)}
	}
	switch schema {
	case "string":
		if zero {
			return ""
		}
		return "synthetic"
	case "boolean":
		return !zero
	case "integer":
		if zero {
			return 0
		}
		return 2
	case "number":
		if zero {
			return 0
		}
		return 25.5
	}
	result := map[string]any{}
	for key, typ := range models[schema] {
		result[key] = fixtureV3Model(models, typ, zero)
	}
	return result
}

func TestV3ResponseModelsCoverDocumentedFields(t *testing.T) {
	inv := readV3Models(t)
	roots := map[string]reflect.Type{
		"CompanyV3":            reflect.TypeOf(CompanyV3{}),
		"OfficersPageV3":       reflect.TypeOf(PageV3[OfficerV3]{}),
		"EstablishmentsPageV3": reflect.TypeOf(PageV3[EstablishmentV3]{}),
		"SearchCompaniesV3":    reflect.TypeOf(SearchCompaniesV3{}),
		"SuggestionsV3":        reflect.TypeOf(SuggestionsV3{}),
		"V3Problem":            reflect.TypeOf(V3Problem{}),
	}
	for name, typ := range roots {
		t.Run(name, func(t *testing.T) {
			count := checkV3Model(t, inv.Models, name, typ)
			if want, ok := inv.FieldCounts[name]; ok {
				require.Equal(t, want, count, "field inventory must remain complete")
			}
			for _, zero := range []bool{false, true} {
				fixture, err := json.Marshal(fixtureV3Model(inv.Models, name, zero))
				require.NoError(t, err)
				value := reflect.New(typ).Interface()
				require.NoError(t, json.Unmarshal(fixture, value))
				encoded, err := json.Marshal(value)
				require.NoError(t, err)
				require.JSONEq(t, string(fixture), string(encoded), "no documented field may disappear, including zero and false")
			}
		})
	}
}

func TestV3EnrichmentsAndPartialCompany(t *testing.T) {
	ctx := context.Background()
	const raw = `{
	 "numero_entreprise":"001234567",
	 "beneficiaires_effectifs":{"resultats":[{"nom":"Personne fictive","statut":"ancien","pourcentage_parts":0,"details_parts_directes":{"pourcentage_nue_propriete":12.5},"details_droits_vote_indirects":{"pourcentage_usufruit":30}}],"total":1},
	 "actionnaires":{"resultats":[{"type_personne":"morale","personne_morale":{"numero_entreprise":"009876543"},"details_parts":{"nombre_usufruit":2}}],"total":1},
	 "dirigeants":{"resultats":[{"sanctions":{"resultats":[{"description":"Sanction synthétique","montant":{"valeur":0,"devise":"EUR"},"sources":[{"url":"https://example.invalid/source"}]}],"total":1},"personne_politiquement_exposee":{"type":"proche","personnes_associees":[{"fonctions":[{"libelle":"Fonction fictive"}],"relations":[{"types_relation":["famille"],"date_fin":null}]}]}}],"total":1},
	 "comptes":{"resultats":[{"type_compte":"consolides","confidentialite":"partielle","finances":{"chiffre_affaires":123.5,"resultat_net":-10,"capitaux_propres":0},"documents":[{"document_id":"FR_fixture","type_mime":"application/pdf"}]}],"total":1},
	 "documents":{"resultats":[{"document_id":"FR_fixture","parties":[{"titre":"Acte fictif"}]}],"total":1},
	 "publications":{"resultats":[{"categories":["synthetic"],"contenu":"Publication fictive"}],"total":1},
	 "procedures_collectives":[{"publications":[{"id":"fixture"}]}],
	 "entreprises_dirigees":{"resultats":[{"fonctions":[{"libelle":"Président"}]}],"total":1},
	 "filiales":{"resultats":[{"pourcentage_droits_vote":50,"methode_integration":"synthetic"}],"total":1},
	 "inscriptions_registre":[{"registre":{"code":"fr_rcs"},"date_radiation":"2025-01-02"}],
	 "contentieux_juridiques":{"resultats":[{"id":"fixture","autres_parties":[{"personne_physique":{"prenoms":["Test"]},"position":"synthetic"}]}],"total":1},
	 "contacts":{"emails":[{"email":"test@example.invalid"}],"emails_recommandes":[{"email":"recommande@example.invalid"}],"telephones":[{"numero":"0000000000"}],"sites_internet":[{"url":"https://example.invalid"}]},
	 "scoring":{"financier_afdcc_v1":{"note":0,"date_note":"2026-01-02"},"financier_v1":{"note":12.5},"non_financier_v1":{"risque":"synthetic"}},
	 "extension_future":{"reste":"accessible"}
	}`
	for _, status := range []int{200, 206} {
		calls := 0
		c := NewV3("fixture", WithDoer(func(_ *http.Client, req *http.Request) (*http.Response, error) {
			calls++
			require.Equal(t, "comptes,beneficiaires_effectifs,dirigeants", req.URL.Query().Get("champs_supplementaires"))
			res := response(status, raw)
			res.Header.Set("X-Request-Cost", "1.3")
			return res, nil
		}))
		res, err := c.Company(ctx, "FR", "001234567", CompanyV3Params{ChampsSupplementaires: []string{"comptes", "beneficiaires_effectifs", "dirigeants"}})
		require.NoError(t, err)
		require.Equal(t, status, res.StatusCode)
		require.Equal(t, 1, calls)
		b := res.Body
		require.Equal(t, 0.0, *b.BeneficiairesEffectifs.Resultats[0].PourcentageParts)
		require.Equal(t, 30.0, *b.BeneficiairesEffectifs.Resultats[0].DetailsDroitsVoteIndirects.PourcentageUsufruit)
		require.Equal(t, 2.0, *b.Actionnaires.Resultats[0].DetailsParts.NombreUsufruit)
		require.Equal(t, "Sanction synthétique", *b.Dirigeants.Resultats[0].Sanctions.Resultats[0].Description)
		require.Equal(t, []string{"famille"}, b.Dirigeants.Resultats[0].PersonnePolitiquementExposee.PersonnesAssociees[0].Relations[0].TypesRelation)
		require.Equal(t, -10.0, *b.Comptes.Resultats[0].Finances.ResultatNet)
		require.Equal(t, "FR_fixture", *b.Comptes.Resultats[0].Documents[0].DocumentId)
		require.Equal(t, "Acte fictif", *b.Documents.Resultats[0].Parties[0].Titre)
		require.Equal(t, "Publication fictive", *b.Publications.Resultats[0].Contenu)
		require.Equal(t, "fixture", *b.ProceduresCollectives[0].Publications[0].Id)
		require.Equal(t, "Président", *b.EntreprisesDirigees.Resultats[0].Fonctions[0].Libelle)
		require.Equal(t, 50.0, *b.Filiales.Resultats[0].PourcentageDroitsVote)
		require.Equal(t, "fr_rcs", *b.InscriptionsRegistre[0].Registre.Code)
		require.Equal(t, []string{"Test"}, b.ContentieuxJuridiques.Resultats[0].AutresParties[0].PersonnePhysique.Prenoms)
		require.Equal(t, "recommande@example.invalid", *b.Contacts.EmailsRecommandes[0].Email)
		require.Equal(t, 12.5, *b.Scoring.FinancierV1.Note)
		require.Equal(t, 0.0, *b.Scoring.FinancierAfdccV1.Note)
		require.Contains(t, string(res.RawBody), "extension_future")
		require.Equal(t, "1.3", http.Header(res.Header).Get("X-Request-Cost"))
	}
	// 206 is documented for Company only; do not broaden all success statuses.
	c := NewV3("fixture", WithDoer(func(_ *http.Client, r *http.Request) (*http.Response, error) { return response(206, `{}`), nil }))
	_, err := c.DownloadDocument(ctx, "fixture")
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	require.Equal(t, 206, apiErr.StatusCode)
}

func TestV3EnrichmentNullEmptyAndWrongShapes(t *testing.T) {
	var company CompanyV3
	require.NoError(t, json.Unmarshal([]byte(`{"comptes":null,"contacts":{},"sanctions":{"resultats":[],"total":0},"inscriptions_registre":[],"procedures_collectives":null}`), &company))
	require.Nil(t, company.Comptes)
	require.NotNil(t, company.Contacts)
	require.Nil(t, company.Contacts.Emails)
	require.NotNil(t, company.Sanctions.Resultats)
	require.Empty(t, company.Sanctions.Resultats)
	require.Equal(t, int64(0), *company.Sanctions.Total)
	require.NotNil(t, company.InscriptionsRegistre)
	require.Nil(t, company.ProceduresCollectives)
	for _, raw := range []string{`{"comptes":[]}`, `{"scoring":{"financier_v1":{"note":"12"}}}`, `{"contacts":{"emails":["test@example.invalid"]}}`, `{"beneficiaires_effectifs":{"resultats":[{"details_parts_directes":5}]}}`} {
		var result CompanyV3
		require.Error(t, json.Unmarshal([]byte(raw), &result))
	}
}
