# Conformité à Pappers API V3 — 3.0.1

Référence consultée le **4 décembre 2026** : [documentation V3](https://www.pappers.fr/api/documentation/v3#/), [guide de migration V2 → V3](https://www.pappers.fr/api/documentation/v3/migration-v2-v3#/) et références d'opérations proposées par cette documentation. L'export [OpenAPI](https://www.pappers.fr/api/docs-v3) reste protégé par HTTP 403. Les schémas de réponse ont été lus dans la documentation interactive, tous les objets imbriqués dépliés. Leur inventaire de champs et de types est conservé dans `api/pappers-v3-response-models.json` ; ce fichier n'est pas un export OpenAPI. La conformité décrite ici porte sur les opérations et les champs documentés, pas sur une certification ou une recette sur compte réel.

La version actuelle V2 a été figée dans le tag **[v1.0.2](https://github.com/ritoon/sdk-papers/releases/tag/v1.0.2)**, au commit `3a5a021`, avant ces modifications. La version de l'API fournisseur (3.0.1) est distincte de celle du module Go. Le support V3 initial a été fusionné dans la [PR #13](https://github.com/ritoon/sdk-papers/pull/13). Le complément de typage est proposé sur `codex/pappers-v3-enrichments`, sans nouvelle release du SDK.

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

**✅ exposé et vérifié** : route, paramètres et champs de réponse vérifiés dans la documentation, testés sur transport simulé. Les enrichissements sont désormais entièrement typés ; aucun de leurs objets documentés ne reste en `json.RawMessage`, map ou interface. `Response.RawBody` conserve également les extensions futures du fournisseur.

Préfixe entreprise ci-dessous : `/entreprise/{code_pays}/{numero_entreprise}`. Toutes les méthodes utilisent `GET` et la base `https://api.pappers.fr/v3`.

| État | Route | Méthode de `V3Client` | Paramètres et limites |
|---|---|---|---|
| ✅ | Préfixe entreprise | `Company` | `langue`, `champs_supplementaires`, `classification_activite`, `classification_activite_nace`. Identité et tous les enrichissements documentés typés, y compris les réponses partielles HTTP 206. |
| ✅ | Préfixe + `/dirigeants` | `Officers` | `page`, `par_page`, `champs_supplementaires`. Personnes, fonctions, sanctions et PPE entièrement typées. |
| ✅ | Préfixe + `/etablissements` | `Establishments` | `page`, `par_page`, `numero`, `statut`, `langue` ; résultat paginé et adresses typés. |
| ✅ | `/suggestions/entreprises` | `Suggestions` | `q` et `codes_pays` requis ; `limite`, `langue`, `cible`. Un seul tableau `resultats`, avec `mention`. |
| ✅ | `/recherche/entreprises` | `SearchCompanies` | Tous les paramètres vérifiés : `q`, `codes_pays` requis, `page`, `par_page`, `curseur`, `par_curseur`, `statut`, `code_activite`, `code_postal`, `ville`, dates de création min/max, langue et classifications. Aperçus et pagination entièrement typés et vérifiés. |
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

## Typage des enrichissements

Les modèles couvrent les bénéficiaires effectifs et leurs détentions, actionnaires et démembrements, documents et parties, publications, entreprises dirigées, contentieux et parties adverses, filiales, comptes et finances, procédures collectives, inscriptions aux registres, contacts, scores, sanctions et personnes politiquement exposées (fonctions, sources et personnes associées).

L'inventaire vérifié comporte **484 chemins de champs** pour la fiche entreprise, **89** pour la liste paginée des dirigeants et **39** pour la recherche. Les sous-objets répétés sont comptés à chaque chemin. Les établissements, suggestions et erreurs sont également vérifiés par les tests de contrat.

Les champs d'enrichissement anciennement en `json.RawMessage` deviennent des pointeurs vers des DTO ou des tableaux typés. C'est un changement de type Go pour les utilisateurs de la première version V3 : remplacer le décodage manuel par l'accès direct, en contrôlant les pointeurs et les longueurs de tableaux.

```go
if result.Body.Comptes != nil && len(result.Body.Comptes.Resultats) > 0 {
    account := result.Body.Comptes.Resultats[0]
    if account.Finances != nil && account.Finances.ChiffreAffaires != nil {
        revenue := *account.Finances.ChiffreAffaires
        _ = revenue
    }
}
```

Les pointeurs distinguent une valeur zéro d'une valeur absente/nulle ; ils ne distinguent pas l'absence de `null`. Les tableaux distinguent une collection vide d'une collection nulle au décodage. Pour compatibilité, certains modèles initiaux restent plus larges que le schéma : `PersonV3` pour l'identité, `AddressV3` pour le lieu de naissance et `EstablishmentV3` pour le siège d'un aperçu. Le champ PPE à la racine de `CompanyV3` et `SearchCompaniesV3.ParPage` sont conservés, mais ne sont pas documentés à ces emplacements ; la PPE documentée se trouve sur les dirigeants.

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
- `Company` accepte 200 et 206 : un 206 signale des enrichissements indisponibles et conserve les données obtenues, sans relance automatique facturable. Les autres méthodes restent limitées à leur statut de succès documenté (200).
- Les en-têtes de succès sont conservés, notamment `X-Request-Cost`, `Content-Type` et `Content-Disposition`.
- Les erreurs HTTP V3 exposent `V3APIError`, compatible avec `errors.As` vers `*APIError`. Le statut HTTP fait autorité ; un corps d'erreur non JSON ne masque pas ce statut. Les échecs de lecture et les dépassements de taille restent des erreurs de transport.
- Le corps RFC 9457 français (`type`, `titre`, `statut`, `detail`, `erreurs`) est accessible explicitement via `Problem()`. `Error()`, `fmt` et `slog` n'affichent pas ce corps, même s'il contient un secret. Ne pas journaliser `Problem()`, `RawBody` ou les DTO sans filtrage.
- Les en-têtes de réponse d'erreur et les extensions inconnues du problème ne sont pas exposés. Les retries éventuels relèvent de l'application.

## Preuves et limites

Tests synthétiques dans `v3_test.go` : 14 routes, paramètres, tableaux CSV, encodage de chemin, coexistence V2/V3, collections absentes/vides, valeurs nulles et zéro, curseur terminal, coûts en en-tête, documents binaires, erreurs HTTP et RFC 9457, masquage des secrets, limite de taille et annulation. Aucun appel métier Pappers réel, payant ou modifiant une liste.

`v3_models_test.go` vérifie récursivement chaque champ de l'inventaire et son type Go, puis le décodage et la réémission JSON de tous les champs avec valeurs normales et zéro. Des fixtures indépendantes testent les enrichissements, les formes invalides, les réponses 200/206 et les extensions inconnues. `scripts/generate-v3-types.py` régénère les DTO sans réseau ; leur reproductibilité est contrôlée en CI. Le contrat et le générateur V2 restent inchangés.

La couverture documentaire des champs exposés est complète pour la référence 3.0.1 consultée. L'inventaire n'encode pas toutes les contraintes métier ou énumérations OpenAPI et ne remplace pas l'export fournisseur. Une recette autorisée sur compte réel demeure nécessaire pour confirmer les droits, coûts et données de chaque pays.
