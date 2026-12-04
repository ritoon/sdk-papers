package papers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestV3CompanyAndV2Coexist(t *testing.T) {
	calls := 0
	opts := WithDoer(func(_ *http.Client, r *http.Request) (*http.Response, error) {
		calls++
		require.Equal(t, "https", r.URL.Scheme)
		require.Equal(t, "api.pappers.fr", r.URL.Host)
		require.Equal(t, "fixture-token", r.Header.Get("api-key"))
		require.NotContains(t, r.URL.String(), "fixture-token")
		require.Equal(t, "GET", r.Method)
		if r.URL.Path == "/v2/suivi-jetons" {
			return response(200, `{"jetons_abonnement":10,"jetons_abonnement_utilises":0,"jetons_pay_as_you_go_restants":0}`), nil
		}
		require.Equal(t, "/v3/entreprise/FR/001234567", r.URL.Path)
		require.Empty(t, r.URL.RawQuery) // No paid fields or implicit classifications.
		res := response(200, `{"numero_entreprise":"001234567","code_pays":"FR","nom_entreprise":"Société fictive","forme_juridique":{"code":"5710","libelle":"SAS"},"capital_social":{"valeur":0,"devise":"EUR"},"siege":{"numero":"00123456700012","adresse":{"ligne_1":"1 rue fictive","code_postal":"00000"}},"numeros_tva":[{"numero":"FR00001234567","validite":null}],"nouveau_champ":{"x":true}}`)
		res.Header.Set("X-Request-Cost", "1")
		return res, nil
	})
	result, err := NewV3("fixture-token", opts).Company(context.Background(), "FR", "001234567", CompanyV3Params{})
	require.NoError(t, err)
	require.Equal(t, "001234567", *result.Body.NumeroEntreprise)
	require.Equal(t, float64(0), *result.Body.CapitalSocial.Valeur)
	require.Equal(t, "1 rue fictive", *result.Body.Siege.Adresse.Ligne1)
	require.Nil(t, result.Body.Dirigeants)
	require.Nil(t, result.Body.NumerosTva[0].Validite)
	require.Contains(t, string(result.RawBody), "nouveau_champ")
	require.Equal(t, "1", http.Header(result.Header).Get("X-Request-Cost"))
	require.NoError(t, New("fixture-token", opts).Ping(context.Background()))
	require.Equal(t, 2, calls)
}

func TestV3QueriesAndPagination(t *testing.T) {
	ctx := context.Background()
	var wantPath string
	var wantQuery url.Values
	var raw string
	calls := 0
	c := NewV3("fixture", WithDoer(func(_ *http.Client, r *http.Request) (*http.Response, error) {
		calls++
		require.Equal(t, wantPath, r.URL.Path)
		require.Equal(t, wantQuery, r.URL.Query())
		return response(200, raw), nil
	}))
	wantPath, wantQuery, raw = "/v3/entreprise/BE/0000000001", url.Values{
		"langue": {"en"}, "champs_supplementaires": {"dirigeants,etablissements,comptes"},
		"classification_activite": {"naf_rev_2,naf_2025"}, "classification_activite_nace": {"all"},
	}, `{"dirigeants":{"resultats":[],"total":0},"etablissements":{"resultats":[],"total":0},"comptes":{"resultats":[{"finances":{"chiffre_affaires":123.5}}],"total":1}}`
	company, err := c.Company(ctx, "BE", "0000000001", CompanyV3Params{Langue: Pointer("en"), ChampsSupplementaires: []string{"dirigeants", "etablissements", "comptes"}, ClassificationActivite: []string{"naf_rev_2", "naf_2025"}, ClassificationActiviteNace: []string{"all"}})
	require.NoError(t, err)
	require.NotNil(t, company.Body.Dirigeants)
	require.Empty(t, company.Body.Dirigeants.Resultats)
	require.Equal(t, 123.5, *company.Body.Comptes.Resultats[0].Finances.ChiffreAffaires)
	wantPath, wantQuery, raw = "/v3/entreprise/FR/001234567/dirigeants", url.Values{"page": {"2"}, "par_page": {"1"}, "champs_supplementaires": {"sanctions,personne_politiquement_exposee"}}, `{"resultats":[{"nom":"Personne fictive","personne_physique":{"prenoms":["Test"]},"fonctions":[{"libelle":"Président"}]}],"page":2,"par_page":1,"total":3}`
	officers, err := c.Officers(ctx, "FR", "001234567", OfficersV3Params{Page: Pointer(int64(2)), ParPage: Pointer(int64(1)), ChampsSupplementaires: []string{"sanctions", "personne_politiquement_exposee"}})
	require.NoError(t, err)
	require.Equal(t, int64(3), *officers.Body.Total)
	require.Equal(t, []string{"Test"}, officers.Body.Resultats[0].PersonnePhysique.Prenoms)
	wantPath, wantQuery, raw = "/v3/entreprise/FR/001234567/etablissements", url.Values{"page": {"1"}, "par_page": {"10"}, "numero": {"00123456700012"}, "statut": {"actif"}, "langue": {"fr"}}, `{"resultats":[{"numero":"00123456700012","adresse":{"coordonnees":{"latitude":0,"longitude":0}}}],"page":1,"par_page":10,"total":1}`
	establishments, err := c.Establishments(ctx, "FR", "001234567", EstablishmentsV3Params{Page: Pointer(int64(1)), ParPage: Pointer(int64(10)), Numero: Pointer("00123456700012"), Statut: Pointer("actif"), Langue: Pointer("fr")})
	require.NoError(t, err)
	require.Equal(t, "00123456700012", *establishments.Body.Resultats[0].Numero)
	wantPath, wantQuery, raw = "/v3/suggestions/entreprises", url.Values{"q": {"Fictif & é"}, "codes_pays": {"FR,BE"}, "limite": {"2"}, "cible": {"nom"}, "langue": {"fr"}}, `{"resultats":[{"numero_entreprise":"001234567","mention":"<em>Fictif</em>","nom_entreprise":null}]}`
	suggestions, err := c.Suggestions(ctx, SuggestionsV3Params{Q: Pointer("Fictif & é"), CodesPays: []string{"FR", "BE"}, Limite: Pointer(int64(2)), Cible: Pointer("nom"), Langue: Pointer("fr")})
	require.NoError(t, err)
	require.Equal(t, "<em>Fictif</em>", *suggestions.Body.Resultats[0].Mention)
	require.Nil(t, suggestions.Body.Resultats[0].NomEntreprise)
	wantPath, wantQuery, raw = "/v3/recherche/entreprises", url.Values{"q": {"Fictif"}, "codes_pays": {"FR"}, "page": {"1"}, "par_page": {"2"}, "curseur": {"*"}, "par_curseur": {"10"}, "statut": {"actif"}, "code_activite": {"62.02A"}, "code_postal": {"00000"}, "ville": {"Ville fictive"}, "date_creation_min": {"2020-01-01"}, "date_creation_max": {"2025-01-01"}, "langue": {"fr"}, "classification_activite": {"naf_rev_2"}, "classification_activite_nace": {"all"}}, `{"resultats":[],"total":0,"curseur_suivant":null}`
	search, err := c.SearchCompanies(ctx, SearchCompaniesV3Params{Q: Pointer("Fictif"), CodesPays: []string{"FR"}, Page: Pointer(int64(1)), ParPage: Pointer(int64(2)), Curseur: Pointer("*"), ParCurseur: Pointer(int64(10)), Statut: Pointer("actif"), CodeActivite: Pointer("62.02A"), CodePostal: Pointer("00000"), Ville: Pointer("Ville fictive"), DateCreationMin: Pointer("2020-01-01"), DateCreationMax: Pointer("2025-01-01"), Langue: Pointer("fr"), ClassificationActivite: []string{"naf_rev_2"}, ClassificationActiviteNace: []string{"all"}})
	require.NoError(t, err)
	require.Nil(t, search.Body.CurseurSuivant)
	require.Equal(t, 5, calls) // No pagination or retries in the background.
}

func TestV3Documents(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		path  string
		query url.Values
		call  func(*V3Client) (*Response[[]byte], error)
	}{
		{"/document/FR_fixture", url.Values{}, func(c *V3Client) (*Response[[]byte], error) { return c.DownloadDocument(ctx, "FR_fixture") }},
		{"/entreprise/FR/001234567/document/extrait_pappers", url.Values{"langue": {"en"}}, func(c *V3Client) (*Response[[]byte], error) {
			return c.DownloadPappersExtract(ctx, "FR", "001234567", PappersExtractV3Params{Langue: Pointer("en")})
		}},
		{"/entreprise/FR/001234567/document/rapport_financier", url.Values{"annee": {"2025"}}, func(c *V3Client) (*Response[[]byte], error) {
			return c.DownloadFinancialReport(ctx, "FR", "001234567", FinancialReportV3Params{Annee: Pointer("2025")})
		}},
		{"/entreprise/FR/001234567/document/rapport_financier_afdcc", url.Values{"date_cloture_exercice": {"2025-12-31"}}, func(c *V3Client) (*Response[[]byte], error) {
			return c.DownloadAFDCCFinancialReport(ctx, "FR", "001234567", FinancialReportV3Params{DateClotureExercice: Pointer("2025-12-31")})
		}},
		{"/entreprise/FR/001234567/document/rapport_non_financier", url.Values{}, func(c *V3Client) (*Response[[]byte], error) {
			return c.DownloadNonFinancialReport(ctx, "FR", "001234567")
		}},
		{"/entreprise/FR/001234567/document/declaration_beneficiaires_effectifs", url.Values{}, func(c *V3Client) (*Response[[]byte], error) {
			return c.DownloadBeneficiaryDeclaration(ctx, "FR", "001234567")
		}},
		{"/entreprise/FR/001234567/document/avis_situation_insee", url.Values{}, func(c *V3Client) (*Response[[]byte], error) { return c.DownloadINSEENotice(ctx, "FR", "001234567") }},
		{"/entreprise/FR/001234567/document/extrait_rne", url.Values{}, func(c *V3Client) (*Response[[]byte], error) { return c.DownloadRNEExtract(ctx, "FR", "001234567") }},
		{"/entreprise/FR/001234567/document/statuts", url.Values{}, func(c *V3Client) (*Response[[]byte], error) { return c.DownloadArticles(ctx, "FR", "001234567") }},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			c := NewV3("fixture", WithDoer(func(_ *http.Client, r *http.Request) (*http.Response, error) {
				require.Equal(t, "/v3"+tt.path, r.URL.Path)
				require.Equal(t, tt.query, r.URL.Query())
				require.Contains(t, r.Header.Get("Accept"), "application/pdf")
				res := response(200, "%PDF-synthetic")
				res.Header.Set("Content-Type", "application/pdf")
				res.Header.Set("Content-Disposition", "attachment; filename=fixture.pdf")
				return res, nil
			}))
			res, err := tt.call(c)
			require.NoError(t, err)
			require.Equal(t, []byte("%PDF-synthetic"), res.Body)
			require.Equal(t, res.RawBody, res.Body)
			require.Equal(t, "application/pdf", http.Header(res.Header).Get("Content-Type"))
		})
	}
}

func TestV3ValidationAndEncoding(t *testing.T) {
	ctx := context.Background()
	c := NewV3("fixture", WithDoer(func(_ *http.Client, r *http.Request) (*http.Response, error) {
		t.Fatal("unexpected network request")
		return nil, nil
	}))
	for _, id := range []string{"", " ", ".", ".."} {
		_, err := c.Company(ctx, "FR", id, CompanyV3Params{})
		require.Error(t, err)
	}
	_, err := c.Suggestions(ctx, SuggestionsV3Params{CodesPays: []string{"FR"}})
	require.Error(t, err)
	for _, countries := range [][]string{nil, {}} {
		_, err = c.SearchCompanies(ctx, SearchCompaniesV3Params{CodesPays: countries})
		require.Error(t, err)
	}
	query, err := queryValues(CompanyV3Params{ChampsSupplementaires: []string{}})
	require.NoError(t, err)
	require.Empty(t, query)
	c = NewV3("fixture", WithDoer(func(_ *http.Client, r *http.Request) (*http.Response, error) {
		require.Equal(t, "/v3/entreprise/DE/HRB%20A%2FB%3Fq=1%23x", r.URL.EscapedPath())
		require.Empty(t, r.URL.RawQuery)
		require.Empty(t, r.URL.Fragment)
		return response(200, `{}`), nil
	}))
	_, err = c.Company(ctx, "DE", "HRB A/B?q=1#x", CompanyV3Params{})
	require.NoError(t, err)
}

func TestV3ErrorsAndLogging(t *testing.T) {
	ctx := context.Background()
	for _, status := range []int{400, 401, 402, 403, 404, 429, 500} {
		for _, raw := range []string{`{"type":"about:blank","titre":"fixture-secret","statut":999,"detail":"fixture-secret","erreurs":[{"champ":"q","message":"fixture-secret"}]}`, "not JSON"} {
			calls := 0
			c := NewV3("fixture-secret", WithDoer(func(_ *http.Client, r *http.Request) (*http.Response, error) {
				calls++
				return response(status, raw), nil
			}))
			res, err := c.Company(ctx, "FR", "001234567", CompanyV3Params{})
			require.Nil(t, res)
			require.Equal(t, 1, calls)
			var apiErr *APIError
			require.ErrorAs(t, err, &apiErr)
			require.Equal(t, status, apiErr.StatusCode)
			var v3Err *V3APIError
			require.ErrorAs(t, err, &v3Err)
			require.Equal(t, status, v3Err.StatusCode())
			if json.Valid([]byte(raw)) {
				problem := v3Err.Problem()
				require.Equal(t, "fixture-secret", problem.Detail)
				problem.Erreurs[0].Message = "changed"
				require.Equal(t, "fixture-secret", v3Err.Problem().Erreurs[0].Message)
			}
			for _, value := range []any{c, *c, v3Err, *v3Err} {
				for _, format := range []string{"%v", "%+v", "%#v", "%s", "%x"} {
					require.NotContains(t, fmt.Sprintf(format, value), "fixture-secret")
				}
			}
			require.NotContains(t, v3Err.LogValue().String(), "fixture-secret")
			require.Equal(t, "papers.V3Client{token:[REDACTED]}", c.LogValue().String())
		}
	}
	for _, raw := range []string{"null", "  null ", "not JSON", "[]", "{\"numero_entreprise\":5}"} {
		c := NewV3("fixture", WithDoer(func(_ *http.Client, r *http.Request) (*http.Response, error) { return response(200, raw), nil }))
		_, err := c.Company(ctx, "FR", "001234567", CompanyV3Params{})
		require.Error(t, err)
	}
	c := NewV3("fixture", WithDoer(func(_ *http.Client, r *http.Request) (*http.Response, error) {
		return response(200, strings.Repeat("x", maxResponse+1)), nil
	}))
	_, err := c.DownloadDocument(ctx, "fixture")
	require.ErrorContains(t, err, "volumineuse")
	ctx, cancel := context.WithCancel(ctx)
	cancel()
	_, err = NewV3("fixture").Company(ctx, "FR", "001234567", CompanyV3Params{})
	require.ErrorIs(t, err, context.Canceled)
}
