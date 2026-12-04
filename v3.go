package papers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

const baseURLV3 = "https://api.pappers.fr/v3"

// V3Client utilise exclusivement les routes Pappers V3 françaises (multi-pays).
// Les opérations encore propres à la V2 restent accessibles avec New.
type V3Client struct{ client *Client }

// NewV3 construit un client V3 sans appel réseau ni enrichissement implicite.
func NewV3(token string, opts ...Option) *V3Client { return &V3Client{client: New(token, opts...)} }
func (V3Client) String() string                    { return "papers.V3Client{token:[REDACTED]}" }
func (c V3Client) Format(s fmt.State, _ rune)      { _, _ = io.WriteString(s, c.String()) }
func (c V3Client) LogValue() slog.Value            { return slog.StringValue(c.String()) }

// V3Problem représente le corps RFC 9457, avec les clés françaises de Pappers.
// Ces données distantes peuvent contenir des informations sensibles.
type V3Problem struct {
	Type    string         `json:"type"`
	Titre   string         `json:"titre"`
	Statut  int            `json:"statut"`
	Detail  string         `json:"detail"`
	Erreurs []V3FieldError `json:"erreurs"`
}
type V3FieldError struct {
	Champ   string `json:"champ"`
	Message string `json:"message"`
}

// V3APIError conserve le problème distant sans l'inclure dans les journaux.
// errors.As(err, &apiErr) reste possible avec *APIError.
type V3APIError struct {
	status  int
	problem V3Problem
}

func (e *V3APIError) Error() string   { return (&APIError{StatusCode: e.status}).Error() }
func (e *V3APIError) Unwrap() error   { return &APIError{StatusCode: e.status} }
func (e *V3APIError) StatusCode() int { return e.status }

// Problem retourne une copie du problème distant. Ne pas la journaliser sans filtrage.
func (e *V3APIError) Problem() V3Problem {
	p := e.problem
	p.Erreurs = append([]V3FieldError(nil), p.Erreurs...)
	return p
}
func (e V3APIError) Format(s fmt.State, _ rune) { _, _ = io.WriteString(s, (&e).Error()) }
func (e V3APIError) LogValue() slog.Value       { return slog.StringValue((&e).Error()) }

// pathV3 échappe chaque identifiant comme un segment, sans imposer le format
// SIREN aux pays étrangers. Les segments de navigation sont refusés.
func pathV3(parts ...string) (string, error) {
	escaped := make([]string, len(parts))
	for i, p := range parts {
		if strings.TrimSpace(p) == "" || p == "." || p == ".." {
			return "", errors.New("identifiant Papers V3 invalide")
		}
		escaped[i] = url.PathEscape(p)
	}
	return "/" + strings.Join(escaped, "/"), nil
}

func callV3[T any](c *V3Client, ctx context.Context, parts []string, params any, binary bool, statuses ...int) (*Response[T], error) {
	path, err := pathV3(parts...)
	if err != nil {
		return nil, err
	}
	query, err := queryValues(params)
	if err != nil {
		return nil, err
	}
	if len(statuses) == 0 {
		statuses = []int{http.StatusOK}
	}
	data, status, header, err := c.client.requestAt(ctx, baseURLV3, http.MethodGet, path, query, nil, binary, statuses)
	if err != nil {
		return nil, err
	}
	result := &Response[T]{StatusCode: status, Header: header, RawBody: data}
	if binary {
		result.Body = any(data).(T)
	} else if bytes.Equal(bytes.TrimSpace(data), []byte("null")) || json.Unmarshal(data, &result.Body) != nil {
		return nil, errors.New("réponse Papers V3 JSON invalide")
	}
	return result, nil
}

type CompanyV3Params struct {
	Langue                     *string  `query:"langue"`
	ChampsSupplementaires      []string `query:"champs_supplementaires"`
	ClassificationActivite     []string `query:"classification_activite"`
	ClassificationActiviteNace []string `query:"classification_activite_nace"`
}
type OfficersV3Params struct {
	Page                  *int64   `query:"page"`
	ParPage               *int64   `query:"par_page"`
	ChampsSupplementaires []string `query:"champs_supplementaires"`
}
type EstablishmentsV3Params struct {
	Page    *int64  `query:"page"`
	ParPage *int64  `query:"par_page"`
	Numero  *string `query:"numero"`
	Statut  *string `query:"statut"`
	Langue  *string `query:"langue"`
}
type SuggestionsV3Params struct {
	Q         *string  `query:"q,required"`
	CodesPays []string `query:"codes_pays,required"`
	Limite    *int64   `query:"limite"`
	Langue    *string  `query:"langue"`
	Cible     *string  `query:"cible"`
}
type SearchCompaniesV3Params struct {
	Q                          *string  `query:"q"`
	CodesPays                  []string `query:"codes_pays,required"`
	Page                       *int64   `query:"page"`
	ParPage                    *int64   `query:"par_page"`
	Curseur                    *string  `query:"curseur"`
	ParCurseur                 *int64   `query:"par_curseur"`
	Statut                     *string  `query:"statut"`
	CodeActivite               *string  `query:"code_activite"`
	CodePostal                 *string  `query:"code_postal"`
	Ville                      *string  `query:"ville"`
	DateCreationMin            *string  `query:"date_creation_min"`
	DateCreationMax            *string  `query:"date_creation_max"`
	Langue                     *string  `query:"langue"`
	ClassificationActivite     []string `query:"classification_activite"`
	ClassificationActiviteNace []string `query:"classification_activite_nace"`
}
type PappersExtractV3Params struct {
	Langue *string `query:"langue"`
}
type FinancialReportV3Params struct {
	DateClotureExercice *string `query:"date_cloture_exercice"`
	Annee               *string `query:"annee"`
}

// Company demande la fiche minimale ; les collections sont explicitement optionnelles.
// HTTP 206 conserve les données disponibles ; consulter Response.StatusCode.
func (c *V3Client) Company(ctx context.Context, country, number string, params CompanyV3Params) (*Response[CompanyV3], error) {
	return callV3[CompanyV3](c, ctx, []string{"entreprise", country, number}, params, false, http.StatusOK, http.StatusPartialContent)
}
func (c *V3Client) Officers(ctx context.Context, country, number string, params OfficersV3Params) (*Response[PageV3[OfficerV3]], error) {
	return callV3[PageV3[OfficerV3]](c, ctx, []string{"entreprise", country, number, "dirigeants"}, params, false)
}

// Establishments permet notamment de filtrer par SIRET avec params.Numero.
func (c *V3Client) Establishments(ctx context.Context, country, number string, params EstablishmentsV3Params) (*Response[PageV3[EstablishmentV3]], error) {
	return callV3[PageV3[EstablishmentV3]](c, ctx, []string{"entreprise", country, number, "etablissements"}, params, false)
}
func (c *V3Client) Suggestions(ctx context.Context, params SuggestionsV3Params) (*Response[SuggestionsV3], error) {
	return callV3[SuggestionsV3](c, ctx, []string{"suggestions", "entreprises"}, params, false)
}
func (c *V3Client) SearchCompanies(ctx context.Context, params SearchCompaniesV3Params) (*Response[SearchCompaniesV3], error) {
	return callV3[SearchCompaniesV3](c, ctx, []string{"recherche", "entreprises"}, params, false)
}
func (c *V3Client) DownloadDocument(ctx context.Context, documentID string) (*Response[[]byte], error) {
	return callV3[[]byte](c, ctx, []string{"document", documentID}, struct{}{}, true)
}
func (c *V3Client) DownloadPappersExtract(ctx context.Context, country, number string, params PappersExtractV3Params) (*Response[[]byte], error) {
	return callV3[[]byte](c, ctx, []string{"entreprise", country, number, "document", "extrait_pappers"}, params, true)
}
func (c *V3Client) DownloadFinancialReport(ctx context.Context, country, number string, params FinancialReportV3Params) (*Response[[]byte], error) {
	return callV3[[]byte](c, ctx, []string{"entreprise", country, number, "document", "rapport_financier"}, params, true)
}
func (c *V3Client) DownloadAFDCCFinancialReport(ctx context.Context, country, number string, params FinancialReportV3Params) (*Response[[]byte], error) {
	return callV3[[]byte](c, ctx, []string{"entreprise", country, number, "document", "rapport_financier_afdcc"}, params, true)
}
func (c *V3Client) DownloadNonFinancialReport(ctx context.Context, country, number string) (*Response[[]byte], error) {
	return callV3[[]byte](c, ctx, []string{"entreprise", country, number, "document", "rapport_non_financier"}, struct{}{}, true)
}
func (c *V3Client) DownloadBeneficiaryDeclaration(ctx context.Context, country, number string) (*Response[[]byte], error) {
	return callV3[[]byte](c, ctx, []string{"entreprise", country, number, "document", "declaration_beneficiaires_effectifs"}, struct{}{}, true)
}
func (c *V3Client) DownloadINSEENotice(ctx context.Context, country, number string) (*Response[[]byte], error) {
	return callV3[[]byte](c, ctx, []string{"entreprise", country, number, "document", "avis_situation_insee"}, struct{}{}, true)
}
func (c *V3Client) DownloadRNEExtract(ctx context.Context, country, number string) (*Response[[]byte], error) {
	return callV3[[]byte](c, ctx, []string{"entreprise", country, number, "document", "extrait_rne"}, struct{}{}, true)
}
func (c *V3Client) DownloadArticles(ctx context.Context, country, number string) (*Response[[]byte], error) {
	return callV3[[]byte](c, ctx, []string{"entreprise", country, number, "document", "statuts"}, struct{}{}, true)
}
