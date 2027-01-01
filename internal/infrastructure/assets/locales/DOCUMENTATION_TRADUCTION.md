# Guide de traduction - Hunter Gatherers Concentration

Ce document explique comment ajouter une nouvelle langue au jeu, comment ajouter ou modifier des textes, et comment fonctionne le système d'internationalisation (i18n).

---

## 1. Architecture i18n

Le jeu utilise un gestionnaire de traductions simple basé sur des fichiers JSON :

- **Package :** `../../../ui/i18n/manager.go`
- **Instance globale :** `i18n.Default` (créée dans `init()`, charge `en.json` et `fr.json`)
- **Fichiers de langues :** `internal/infrastructure/assets/locales/{lang}.json`
- **Chargement embarqué :** Les fichiers JSON sont embarqués dans le binaire via `//go:embed *.json` dans `locales.go`

### Fonctionnement

```go
// Récupère la traduction d'une clé
text := i18n.T("menu.title")           // Retourne "Hunter Gatherers Concentration" (en)
// Avec arguments de formatage
text := i18n.T("hud.confrontation", 5) // Retourne "CONFRONTATION! -5 HP"
```

Le système applique un fallback :
1. Cherche dans la langue active
2. Si non trouvée, cherche dans la langue de secours (`en`)
3. Si toujours non trouvée, retourne la clé elle-même

---

## 2. Ajouter une nouvelle langue complète

### Étape 1 : Créer le fichier JSON

Créez un nouveau fichier `internal/infrastructure/assets/locales/{code}.json` où `{code}` est le code ISO de la langue (ex: `de.json` pour l'allemand, `es.json` pour l'espagnol, `it.json` pour l'italien, `ja.json` pour le japonais).

Le fichier doit contenir **toutes** les clés présentes dans `en.json`. Vous pouvez commencer par copier `en.json` et traduire chaque valeur.

### Étape 2 : Ajouter les clés manquantes

Si de nouvelles clés ont été ajoutées depuis la dernière mise à jour des fichiers de langue, assurez-vous qu'elles sont présentes dans tous les fichiers JSON.

### Étape 3 : Tester

Le fichier JSON est automatiquement chargé au démarrage via `//go:embed`. La nouvelle langue apparaîtra automatiquement dans le sélecteur de langue de l'écran titre (la liste est générée dynamiquement via `i18n.Default.AvailableLanguages()`).

### Exemple : ajouter l'allemand

1. Copiez `en.json` vers `de.json`
2. Traduisez toutes les valeurs (gardez les clés identiques)
3. Sauvegardez et lancez le jeu
4. Le drapeau allemand apparaît dans la fenêtre de sélection de langue

---

## 3. Ajouter ou modifier un texte existant

### Étape 1 : Ajouter la clé dans les fichiers JSON

Ouvrez `en.json` et `internal/infrastructure/assets/locales/fr.json` (ainsi que tout autre fichier de langue existant) et ajoutez la nouvelle clé :

```json
"nouvelle.cle": "Valeur en anglais",
"autre.cle": "Valeur avec %d argument",
```

### Étape 2 : Utiliser la clé dans le code Go

Remplacez les textes en dur (hardcoded) par des appels à `i18n.T()` :

```go
// Avant
textutil.Draw(screen, "GAME OVER", x, y, color.White)

// Après
textutil.Draw(screen, i18n.T("gameover.title"), x, y, color.White)
```

Avec arguments :

```go
// Avant
msg := fmt.Sprintf("CONFRONTATION! -%d HP", damage)

// Après
msg := fmt.Sprintf(i18n.T("hud.confrontation"), damage)
```

> **Important :** `i18n.T()` utilise `fmt.Sprintf` en interne si des arguments sont fournis. Ne passez pas d'arguments si la chaîne ne contient pas de directives de formatage (`%d`, `%s`, etc.), sinon Go lèvera une erreur de compilation.

### Étape 3 : Vérifier que le texte est rendu à chaque frame

Pour que le changement de langue soit pris en compte immédiatement, le texte doit être redessiné à chaque frame dans la fonction `Render()`. C'est déjà le cas pour tous les écrans du jeu (HUD, renderer, title_screen, etc.).

---

## 4. Clés de traduction par catégorie

Voici la liste des catégories de clés et leur usage :

| Préfixe | Usage | Exemple |
|---------|-------|---------|
| `menu.*` | Écran titre (boutons, titre, hint) | `menu.title`, `menu.adventure`, `menu.hint`, `menu.tutorial` |
| `tutorial.*` | Module Tutoriel (consignes, feedback, effets, niveaux) | `tutorial.title`, `tutorial.instruction.flip_to`, `tutorial.effect.invert` |
| `language.*` | Sélecteur de langue | `language.title` |
| `profile.*` | Menu des profils (sauvegarde) | `profile.title`, `profile.empty_slot` |
| `difficulty.*` | Sélecteur de difficulté | `difficulty.title`, `difficulty.easy` |
| `action.*` | Contrôles et raccourcis | `action.click`, `action.help` |
| `hud.*` | Messages de jeu (combat, toxicité, niveau) | `hud.confrontation`, `hud.level_reached` |
| `victory.*` | Écran de victoire | `victory.title`, `victory.total_score` |
| `gameover.*` | Écran de défaite | `gameover.title`, `gameover.sub` |
| `help.*` | Fenêtre d'aide (contrôles, catégories) | `help.title`, `help.key_wasd` |
| `stats.*` | Statistiques de zone | `stats.title` |
| `inventory.*` | Inventaire | `inventory.title`, `inventory.empty` |
| `atlas.*` | Atlas des assets | `atlas.title`, `atlas.prev`, `atlas.next`, `atlas.altside` |
| `btn.*` | Labels des boutons d'interface | `btn.match`, `btn.skip`, `btn.close` |
| `label.*` | Labels courts (jauges, tour, score) | `label.hp`, `label.turn`, `label.score` |
| `msg.*` | Messages système | `msg.spawn_entities`, `msg.game_over` |
| `debug.*` | Fenêtre de débogage (F12) | `debug.title`, `debug.player_stats` |

---

## 5. Bonnes pratiques

1. **Toujours utiliser des clés anglaises** : Les clés elles-mêmes doivent être en anglais (ex: `menu.title`), même si la valeur est en français.
2. **Ne pas inclure de variables dans les clés** : Utilisez `i18n.T("hud.confrontation", damage)` plutôt que `i18n.T("hud.confrontation_" + damage)`.
3. **Maintenir la cohérence entre les fichiers** : Quand vous ajoutez une clé dans `en.json`, ajoutez-la aussi dans `fr.json` et tous les autres fichiers de langue.
4. **Ne pas traduire les clés** : Les clés restent en anglais ; seules les valeurs changent.
5. **Ne pas traduire les messages console** : Les `fmt.Printf` destinés à la console de développement ne doivent pas être traduits.
6. **Échapper les caractères spéciaux JSON** : Utilisez `\"` pour les guillemets à l'intérieur des valeurs JSON.

---

## 6. Exemple concret : ajouter un nouveau texte

Supposons que vous vouliez ajouter un bouton "SAUVEGARDER" dans un menu.

### 1. Dans `en.json` :
```json
"menu.save": "SAVE"
```

### 2. Dans `fr.json` :
```json
"menu.save": "SAUVEGARDER"
```

### 3. Dans le code Go :
```go
textutil.Draw(screen, i18n.T("menu.save"), x, y, color.White)
```

### 4. Résultat
- En anglais : "SAVE"
- En français : "SAUVEGARDER"

---

## 7. Vérification avant commit

Avant de valider une modification de traduction :

1. **Lancez les tests :** `go test ./...`
2. **Lancez le build :** `go build ./...`
3. **Testez manuellement :** Lancez le jeu, changez de langue via le sélecteur, et vérifiez que tous les textes s'affichent correctement dans la nouvelle langue.
4. **Vérifiez qu'aucun texte en dur n'a été oublié :** Recherchez les `textutil.Draw` et `fmt.Printf` avec des chaînes en dur dans les fichiers UI.

---

## 8. Structure des fichiers concernés

```
internal/
├── domain/
│   ├── event/
│   │   └── event.go              # Ajout de NewLanguageChangedEvent
│   └── persistence/
│       └── config.go             # Champ Language dans UserConfig
├── ui/
│   ├── i18n/
│   │   └── manager.go            # Manager i18n, AvailableLanguages()
│   ├── renderer/
│   │   ├── title_screen.go       # Bouton drapeau, fenêtre de langue
│   │   ├── save_menu.go          # Menu des profils traduit
│   │   └── board_renderer.go     # Labels des boutons d'action
│   ├── hud/
│   │   ├── hud.go                # Messages, fenêtres, jauges traduits
│   │   └── difficulty_selection.go # Fenêtre de difficulté traduite
│   └── actionbuttons/
│       └── manager.go            # Labels des 4 boutons d'action
└── app/
    └── app.go                    # Wiring langue (sauvegarde, événement)
```

---

## 9. Maintenance

Quand vous ajoutez une nouvelle fonctionnalité avec du texte à l'écran :

1. Ajoutez la clé dans `en.json` et `fr.json` (et les autres langues si elles existent)
2. Utilisez `i18n.T("votre.cle", args...)` dans le code Go
3. Testez le changement de langue en cours de partie
4. Mettez à jour ce document si nécessaire

---

*Ce document est à maintenir à jour à chaque modification du système i18n ou ajout de nouvelles langues.*