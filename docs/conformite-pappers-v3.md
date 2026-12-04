# Conformité à Pappers API V3 — 3.0.1

Référence consultée le **4 décembre 2026** : [documentation V3](https://www.pappers.fr/api/documentation/v3#/), [guide de migration V2 → V3](https://www.pappers.fr/api/documentation/v3/migration-v2-v3#/) et références d'opérations proposées par cette documentation. L'export [OpenAPI](https://www.pappers.fr/api/docs-v3) n'a pas pu être téléchargé (protection HTTP 403) ; les extraits de certaines réponses sont tronqués. Ce document décrit la couverture vérifiée, pas une certification ni un audit exhaustif du schéma.

La version actuelle V2 a été figée dans le tag **[v1.0.2](https://github.com/ritoon/sdk-papers/releases/tag/v1.0.2)**, au commit `3a5a021`, avant ces modifications. La version de l'API fournisseur (3.0.1) est distincte de celle du module Go. Le support V3 est proposé sur la branche `codex/pappers-v3`, sans nouvelle release V3 du SDK.

## Choix de migration

`papers.New(token)` conserve la V2 ; `papers.NewV3(token)` expose exclusivement la V3 via un `V3Client` distinct. Les mêmes options de transport sont acceptées. Il n'y a pas de bascule implicite ni de repli automatique entre versions. Cette coexistence suit le guide officiel : la V3 ne propose pas encore toutes les opérations V2.

```go
v3 := papers.NewV3(token)
result, err := v3.Company(ctx, "FR", "001234567", papers.CompanyV3Params{
    ChampsSupplementaires: []string{"dirigeants", "etablissements"},
    ClassificationActivite: []string{"naf_rev_2"},
})
if err != nil {
    return err
}
// result.Body.NumeroEntreprise, result.Body.Siege.Adresse, etc.
cost := http.Header(result.Header).Get("X-Request-Cost")
_ = cost
```

Les champs supplémentaires ne sont jamais ajoutés automatiquement. Les suggestions et recherches V3 sont facturées par résultat selon la documentation : migrer un écran d'autocomplétion V2 peut donc modifier son coût. Les droits, pays disponibles, combinaisons de filtres et règles métier restent contrôlés par Pappers.

## Couverture des 14 opérations

**✅ exposé et vérifié** : route, paramètres et format de résultat vérifiés dans la documentation, testés sur transport simulé. **🟡 projection partielle** : transport et paramètres disponibles, mais une partie des objets imbriqués reste en `json.RawMessage`. Dans tous les cas, `Response.RawBody` conserve le corps complet ; il ne constitue pas un typage exhaustif du contrat.

Préfixe entreprise ci-dessous : `/entreprise/{code_pays}/{numero_entreprise}`. Toutes les méthodes utilisent `GET` et la base `https://api.pappers.fr/v3`.

| État | Route | Méthode de `V3Client` | Paramètres et limites |
|---|---|---|---|
| 🟡 | Préfixe entreprise | `Company` | `langue`, `champs_supplementaires`, `classification_activite`, `classification_activite_nace`. Identité, adresse, forme juridique, activités, capital, effectif, TVA et collections dirigeants/établissements projetés ; autres enrichissements en JSON brut. |
| 🟡 | Préfixe + `/dirigeants` | `Officers` | `page`, `par_page`, `champs_supplementaires`. Personnes et fonctions typées ; sanctions/PPE en JSON brut. |
| ✅ | Préfixe + `/etablissements` | `Establishments` | `page`, `par_page`, `numero`, `statut`, `langue` ; résultat paginé et adresses typés. |
| ✅ | `/suggestions/entreprises` | `Suggestions` | `q` et `codes_pays` requis ; `limite`, `langue`, `cible`. Un seul tableau `resultats`, avec `mention`. |
| 🟡 | `/recherche/entreprises` | `SearchCompanies` | Tous les paramètres vérifiés : `q`, `codes_pays` requis, `page`, `par_page`, `curseur`, `par_curseur`, `statut`, `code_activite`, `code_postal`, `ville`, dates de création min/max, langue et classifications. Aperçus et pagination projetés ; vérification exhaustive du schéma de réponse restante. |
| ✅ | `/document/{document_id}` | `DownloadDocument` | Identifiant renvoyé par Pappers ; contenu binaire et en-têtes. |
| ✅ | Préfixe + `/document/extrait_pappers` | `DownloadPappersExtract` | `langue` facultative. |
| ✅ | Préfixe + `/document/rapport_financier` | `DownloadFinancialReport` | `annee` ou `date_cloture_exercice`, transmis explicitement. |
| ✅ | Préfixe + `/document/rapport_financier_afdcc` | `DownloadAFDCCFinancialReport` | Nouveau rapport ; mêmes paramètres d'exercice. |
| ✅ | Préfixe + `/document/rapport_non_financier` | `DownloadNonFinancialReport` | Pays et numéro dans le chemin. |
| ✅ | Préfixe + `/document/declaration_beneficiaires_effectifs` | `DownloadBeneficiaryDeclaration` | Droits fournisseur à vérifier sur compte réel. |
| ✅ | Préfixe + `/document/avis_situation_insee` | `DownloadINSEENotice` | Pays et numéro dans le chemin. |
| ✅ | Préfixe + `/document/extrait_rne` | `DownloadRNEExtract` | Remplace le nom de route V2 `extrait_inpi`. |
| ✅ | Préfixe + `/document/statuts` | `DownloadArticles` | Pays et numéro dans le chemin. |

Les tableaux de paramètres sont encodés en listes séparées par des virgules, conformément aux descriptions textuelles du fournisseur. Les valeurs scalaires facultatives sont des pointeurs. La présence des paramètres obligatoires est vérifiée ; les plages, énumérations et contraintes métier sont validées par le serveur.

## Différences à prendre en compte dans les applications

| V2 | V3 |
|---|---|
| `siren` en query | `code_pays` et `numero_entreprise` dans le chemin |
| Fiche par SIRET | `Establishments(ctx, "FR", siren, EstablishmentsV3Params{Numero: Pointer(siret)})` |
| `representants[]`, `etablissements[]` implicites | Collections explicitement demandées, objets `{resultats, total}` |
| `capital`, `forme_juridique`, adresse à plat | `capital_social`, objet `forme_juridique`, `siege.adresse` |
| `numero_tva_intracommunautaire` | `numeros_tva[]` ; contrôle VIES explicite avec `numeros_tva.validite` |
| `code_naf` en NAF rév. 2 | `activites[]` ; préciser `classification_activite=naf_rev_2` pour garder cette nomenclature |
| Dates `*_formate` | Dates ISO ; formatage d'affichage à la charge de l'application |
| Plusieurs cibles de suggestions | Une `cible` (`nom` ou `numero`) ; `limite` remplace `longueur` |
| `curseurSuivant` | `curseur_suivant`, nul à la fin |
| Token de document | `document_id` tel que renvoyé par la V3 |

Les collections volumineuses peuvent dépasser 4 Mio : utiliser les routes paginées pour les dirigeants et établissements. Le SDK ne parcourt aucune page automatiquement. Le guide indique `page` à partir de 1 et `par_page` par défaut à 10. Les anciens bénéficiaires effectifs peuvent être présents : filtrer leur statut selon le besoin métier. Les dirigeants renvoyés sont ceux en fonction, hors commissaires aux comptes.

## Ce qui reste en V2

Le guide officiel indique encore absents de la V3 : fiche association dédiée, recherches de dirigeants/bénéficiaires/documents/publications, comptes annuels détaillés et XLSX, cartographie, conformité d'une personne physique, suivi des crédits, surveillance et plusieurs enrichissements métier. Les méthodes correspondantes et décodeurs de webhooks du client V2 restent disponibles. `Usage` et `Ping` restent exclusivement sur `Client` V2 ; aucune requête facturable V3 n'est utilisée pour inventer un ping.

## Transport, erreurs et confidentialité

- Authentification par en-tête `api-key`, aucun jeton dans l'URL. Identifiants de chemin échappés individuellement ; segments vides, `.` et `..` refusés.
- Redirections interdites, délai de 25 secondes, réponse limitée à 4 Mio, aucun retry automatique. Les documents sont chargés en mémoire.
- Les en-têtes de succès sont conservés, notamment `X-Request-Cost`, `Content-Type` et `Content-Disposition`.
- Les erreurs HTTP V3 exposent `V3APIError`, compatible avec `errors.As` vers `*APIError`. Le statut HTTP fait autorité ; un corps d'erreur non JSON ne masque pas ce statut. Les échecs de lecture et les dépassements de taille restent des erreurs de transport.
- Le corps RFC 9457 français (`type`, `titre`, `statut`, `detail`, `erreurs`) est accessible explicitement via `Problem()`. `Error()`, `fmt` et `slog` n'affichent pas ce corps, même s'il contient un secret. Ne pas journaliser `Problem()`, `RawBody` ou les DTO sans filtrage.
- Les en-têtes de réponse d'erreur et les extensions inconnues du problème ne sont pas exposés. Les retries éventuels relèvent de l'application.

## Preuves et limites

Tests synthétiques dans `v3_test.go` : 14 routes, paramètres, tableaux CSV, encodage de chemin, coexistence V2/V3, collections absentes/vides, valeurs nulles et zéro, curseur terminal, coûts en en-tête, documents binaires, erreurs HTTP et RFC 9457, masquage des secrets, limite de taille et annulation. Aucun appel métier Pappers réel, payant ou modifiant une liste.

Les DTO V3 sont maintenus manuellement ; le générateur et le contrat figé V2 restent inchangés. Pour revendiquer une conformité exhaustive V3, il reste à importer un contrat OpenAPI complet et non tronqué, vérifier tous les champs et compléter le typage des enrichissements. Une recette autorisée sur compte réel demeure nécessaire pour confirmer les droits, coûts et données de chaque pays.
