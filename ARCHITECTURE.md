# Architecture du projet

Ce document décrit l'architecture complète de "Hunter-Gatherers Concentration".

```
cmd/game              # Point d'entrée
    main.go           # Lance la boucle Ebiten

/internal
    /app              # Orchestration haut niveau
        app.go        # Wiring des dépendances, callbacks
        
    /game             # Implémentation de l'interface ebiten.Game
        game.go       # Adapte l'app pour Ebiten
        
    /domain           # Cœur métier (pur, testable)
        README.md     # Documentation des patterns
        game.go       # Ré-export des types (Façade)
        /system       # Logique centrale (World, Engine, ECS Systems)
        /board        # Plateau, grilles, positions (gère la géométrie)
        /entity       # Identités, Manager, États (TileState, Type)
        /component    # Données ECS (Lifecycle, Matchable...)
        /creature     # Créatures, IA et mouvements avancés
        /resource     # Ressources récoltables
        /event        # Bus d'événements
        /player       # Stats, inventaire, altérations d'état (StatusEffects)
        /meta         # Progression entre missions, paramètres de difficulté
        /association  # Système de Memory (Strategy pattern)
        
    /usecase          # Actions applicatives
        commands.go   # Command pattern (RevealTile, MatchTiles...)
        
    /infrastructure   # Détails techniques
        /assets       # Gestion des sprites/couleurs et dictionnaire I18N
            /locales  # Fichiers de langues JSON (en.json, fr.json)
        /loader       # Chargement JSON/config
        /persistence  # Implémentations des dépôts (JSON, Web)
        /gamejolt     # Client API Game Jolt (Sessions & Scores)
        
    /ui               # Interface utilisateur
        /i18n         # Gestionnaire d'internationalisation (I18N)
        /renderer     # Dessin du plateau
        /tutorial     # Module Tutoriel (écran, exercice, manager, indications)
        /input        # Gestion souris/clavier
        /hud          # Affichage infos
        /actionbuttons # Gestionnaire réactif des 4 boutons d'action du Playmat
```

## Flux de données

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   Input     │────▶│  Usecase    │────▶│   Domain    │
│ (Souris/    │     │  (Command)  │     │  (World)    │
│  Clavier)   │     │             │     │             │
└─────────────┘     └─────────────┘     └──────┬──────┘
                                               │
                                               ▼
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   Ebiten    │◀────│    Game     │◀────│  Renderer   │
│   (Affiche) │     │   (Loop)    │     │   (HUD)     │
└─────────────┘     └─────────────┘     └─────────────┘
```

## Couches

### 1. Domain (Cœur métier)

**Aucune dépendance externe** (sauf uuid). Contient :
- La logique pure du jeu
- Les règles métier (associations, maturation...)
- Les tests unitaires

**Architecture interne :**

Le domaine utilise une architecture **Entity-Component-System (ECS)** améliorée :

- **Entities** : Chaque entité (créature, ressource, structure, piège) possède :
  - Un identifiant unique (ID)
  - Une position sur une grille
  - Un état (TileState : Hidden, Revealed, Matched, Blocked, Cumuled)
  - Des tags dynamiques pour le comportement ou le rendu (ex: `moss_lure`, `dangerous_on_reveal`)
  - Des composants optionnels (Lifecycle, Matchable, CreatureAI, `Facing` = données D4 pures `{Transform, FlatFlipParity}`, etc.)
  - **Creature** : Possède une `ThreatZone` définissant ses angles d'attaque (Forward, Backward, Left, Right). Supporte **8 directions cardinales et ordinales** transformées par son orientation unifiée (intrinsèque + D4).

- **Manager** : Centralise la gestion des entités.
  - **Mise en cache et versionnement** : Utilise un cache (`cacheByType` + `dirtyTypes`) pour `GetByType` afin d'éviter les tris et allocations inutiles à chaque appel, ainsi qu'un compteur par type (`typeVersions`, lu via `GetTypeVersion`). Les deux sont mis à jour lors d'un `Register` ou `Remove`.

- **Board/Grid** : Gère la géométrie du plateau
  - Chaque tuile contient une référence optionnelle à une entité.
  - Les tuiles ne portent plus d'état ; c'est l'entité qui le porte.
  - Plusieurs entités peuvent être empilées sur une même parcelle (`EntitiesID []string`).
  - Les actions de masquage (Skip, Fin de tour, F6) s'appliquent à **toute la pile** d'une parcelle.
  - Permet la recherche rapide des entités par position.
  - **Inventory Grid** : L'inventaire est désormais une grille logicielle (`InventoryGridID`), permettant un traitement spatial uniforme (hover, highlights).
  - **Tilt (Pente)** : Chaque parcelle possède une direction de pente utilisée pour définir l'animation de fermeture "naturelle" des tuiles. Les transformations sont cumulatives (`apply * current`).
  - **Transformation D4 Unifiée** : Les UVs des tuiles (face et dos) sont transformés par la D4 de l'entité, y compris pour les créatures et ressources. Les croix et silhouettes suivent la rotation/miroir. Le dos utilise un miroir horizontal supplémentaire (`1.0 - u`).
  - **Cumul (Merge)** : Les entités peuvent être fusionnées pour augmenter leur `CumulationLevel` (0 à 2+). Cela influence les règles de match et le rendu (échelle x1.15 par niveau + liseré « octogone + pointes » coloré si révélé, dessiné via `cumul_border.go` sur la géométrie transformée de la face, commun au plateau et à l'inventaire). Le fond `Bg` de la palette de l'entité remplit l'intérieur du liseré (`drawCumulFill`, silhouette transparente par-dessus) et les cadres d'icônes des boutons d'action reprennent la même forme selon le niveau (`drawCumulButtonFrame`), la couleur restant celle du bouton. Pour le WASM, les liserés, cadres et pastilles sont **pré-rendus une seule fois au démarrage** (`assets.GenerateCumulBorderSprite` / `GenerateCumulButtonFrameSprite` / `GenerateBehaviorDotSprite` / `GenerateStageBadgeSprite`, mis en cache via `GetCumulBorderSprite` / `GetCumulFrameSprite` / `GetBehaviorDotSprite` / `GetStageBadgeSprite`) : 1 `DrawTriangles` ou `DrawImage` par élément au lieu de dizaines de `vector.StrokeLine` par frame. Les rectangles du HUD utilisent un pixel blanc 1×1 pré-alloué (`HUD.fillRect` / `strokeRect`) et les effets d'action utilisent un `xorshift64*` local (`actionbuttons/xorshift.go`) plutôt que `math/rand`.
  - **Anti-Cheat** : Le `World` possède un flag `IsCheated` activé par l'usage de commandes de debug/navigation rapide, invalidant les scores Game Jolt (soumission de 0 XP).
  - **Soumission Game Jolt** : `Application.submitScoreAndCloseSession(outcome)` est appelée sur toutes les fins (Victoire, Défaite, Fuite, Abandon via `ReturnToMenu`), avec `scoreMu` / `scoreSubmitted` / `escapeUsed` / `scoreDone` pour garantir une soumission unique et sans course. `calculateFinalScore()` délègue à `usecase.FinalScore(RunExperience, items)` : `RunExperience` **intacte** + valeur des butins restants (`LootValue` divisée par 10 : `10/25/50/100…` selon le cumul ; source unique aussi utilisée par `drawGameOver()`, `renderVictoryWindow()` et `renderEscapeWindow()`). `OnEscape` affiche une fenêtre de fin orange dédiée (`HUD.ShowEscape()` / `renderEscapeWindow`), distincte de la victoire verte et du Game Over rouge. `formatGameJoltScore()` produit `"<XP> XP | <Difficulté> | <Issue>"` (+ `" (triche)"` si triche, ≤ 50 caractères), avec `Victoire` pour le portail de la zone de fin (`OnVictory`) et `Fuite` pour l'extraction via le butin portail portable (`OnEscape`, timer 5 s ou `END GAME`) ; `sort` reste le score numérique ; `ScoreAdd` puis `SessionClose()` s'enchaînent dans une goroutine, avec attente bornée à 2 s au retour au menu. `client.go` reste inchangé.

- **Systems** : Mettent à jour l'état du monde via l'**Engine** (`engine.go`).
  - **Engine** : Chef d'orchestre du domaine. Il sépare la logique en trois cycles :
    - `Reset()` : Nettoie l'état interne de tous les systèmes (Previews, Mouvements, Combos) lors du démarrage d'une nouvelle session. Garantit qu'aucune donnée de la partie précédente ne persiste (ex: déclencheurs de mouvement des Stonewardens).
    - `Update()` : Cycle par tour (IA, maturation, fin de tour).
    - `UpdateFrame(dt)` : Cycle temps réel à 60 FPS (Timers, évènements UI, prévisualisation).
  - **CreatureAISystem** : Gère les comportements de base des créatures
  - **CreatureMovementSystem** : Implémente le système de mouvement avancé (triggers, navigation, modes). **Filtre par grille** : stocke les révélations dans `RevealedTile{Position, GridID}`. `TriggerOnReveal`, `TriggerOnEcho`, `TriggerProximity` ne réagissent qu'aux événements sur la grille de la créature. **Wandering fallback** : les créatures avec `NavAttraction`/`NavRepulsion` errent aléatoirement quand leur trigger ne se déclenche pas ET que leur cible n'existe pas sur la grille.
  - **ResourcePropagationSystem** : Gère la multiplication des ressources sur les cases adjacentes. Émet l'événement `ResourcePropagated` enrichi des positions `from` et `to` pour l'UI.
  - **ResourceLifecycleSystem** : Gère la maturation des ressources. Supporte les **cycles cycliques** (`Cyclic: true`) : les ressources reviennent au stade 0 après le stade maximum. La propagation a lieu au début du dernier stade (`TurnsInStage == 0`) et le compteur de propagation est réinitialisé à chaque nouveau cycle.
  - **ToxicitySystem** : Calcule les dégâts de poison cumulés et dégressifs infligés au joueur par les ressources révélées (ex: Dreamberry stade 4). **Ne vérifie que la grille actuelle** (`world.CurrentGridID`).
  - **LootSystem** : Transforme les matches réussis en entités `TypeLoot` et les place sur la grille d'inventaire. Le butin hérite du niveau de cumul de la paire.
  - **TrackSystem** : Gère la décomposition temporelle des traces (décrément de `Duration` à chaque tour, suppression définitive à 0).
  - **RevealAttackSystem** (variante `fair`) : système piloté par la difficulté (`MaxSafeReveals`) et le compteur de révélations manuelles de chaque entité. L'agressivité est indépendante pour chaque tuile/créature.
  - **AggressionSystem** (variantes `brave` et défaut) : ancienne version modulaire (base par espèce + facteurs `reveals`, `patience`, `inventory`, `species_anger`, `empty_plots`, `toxic_dreamberry`). Ses listeners sont actifs et la base ainsi que les facteurs sont multipliés par `AggressionMult`.

- **CreatureAttackEffectSystem** : Centralise les conséquences logiques mondiales des attaques réussies. S'abonne à `CreatureAttacked` et applique des changements permanents ou majeurs au monde (ex: rotation de grille du Stonewarden, déclenchement des troubles cognitifs Aphasia, Ataxia, Agnosia, Amnesia, Vertigo — uniquement si `hit_target` présent dans le payload, i.e. attaque qui touche le joueur).

- **ComboSystem** (Priority 10) : Gère le système de combo (associations consécutives). S'abonne à `TileMatched` pour incrémenter le compteur et calculer la juiciness (1-5), sauf pour une paire de pièges (`entity_type == "trap"` / `trap_neutralization`) qui maintient le combo à son niveau actuel sans bonus ni reset (affichage rafraîchi via `ComboTriggered("TRAP!")`) ; `DiscardTrapCommand` (RETIRER / TAKE OFF) appelle `Engine.ResetCombo()` et brise le combo. S'abonne à `TileMerged` pour publier un message sans incrémenter. S'abonne à `PlayerDamaged` pour réinitialiser le combo en cas d'erreur (`invalid_match`, `skipped_valid_match`). Publie `ComboTriggered` via `PublishImmediate` (sinon perdu dans `ProcessQueue`). Le message est rendu par le HUD dans la `ComboZone` (270×40px, en haut à droite) avec un fond coloré par niveau, un outline noir 8-directions, et un slide-in depuis la droite.

- **Animations Organiques** :
  - **Propagation (Division Cellulaire)** : Lorsqu'une ressource se multiplie, une animation de type `propagate` est déclenchée. Elle simule une division organique en deux phases :
    1. **Phase d'extension** (progress 0.0 à 0.5) : Les angles de "tête" de la nouvelle tuile s'élancent vers la destination tandis que la "traîne" reste ancrée.
    2. **Phase de stabilisation** (progress 0.5 à 1.0) : La tête se fixe et la traîne rejoint la position cible pour restaurer la forme carrée.
    - **Filament élastique** : Un quadrilatère blanc semi-transparent relie les deux tuiles, s'affinant sur l'axe de déplacement durant la phase 2 avant de disparaître (rupture de tension).
    - **Brouillard de Guerre** : L'animation s'effectue exclusivement sur le **DOS** de la tuile (`tile_hidden`) pour respecter le secret du Memory en fin de tour.


- **Interface `Hoverable`** : Unifie l'interaction de survol pour les tuiles, les sorties de navigation et les objets de l'inventaire. Centralise la logique d'autorisation (ex: blocage des tuiles scellées).

- **TurnTimer** (`timer.go`) : Compte à rebours temps réel par tour
  - Décrémente à chaque frame (60 fps)
  - Déclenche un auto-skip à l'expiration ; avec deux tuiles révélées, l'auto-skip applique la même logique pénalisante qu'un Skip utilisateur
  - Phase de panique (< 3s) utilisée pour les feedbacks visuels (pulse Sanity Gauge)
  - Durée maximale synchronisée avec `meta.DifficultySettings.TurnTimerDuration`
  - **Remaining** : Utilisé par `TriggerLumiflyEffect` pour calculer la durée de persistance des silhouettes dorées (temps restant du tour, pas la durée totale).
  - **Time Scaling** : Vitesse adaptée selon contexte dans `Engine.UpdateFrame` :
    - Grille vide → `Stop()` (0%)
    - Preview/Animation → 50% vitesse (`dt * 0.5`)
    - Normal → 100%

- **World.ActiveAnimationCount** : Compteur d'animations actives (flip, slide, attack). Incrémenté par `AnimationStarted`, décrémenté par `AnimationEnded` (handlers dans `BoardRenderer.SubscribeToEvents`).

- **Suivi de Progression et Score** :
  - `TotalExperience` : Cumul de l'expérience acquise entre les parties (sert au passage des niveaux) ; non affichée au joueur. C'est aussi la base de `Meta.LastScore` / `Meta.MaxScore` (cumul inter-runs **sans butin**), distinct du score de fin de run.
  - `RunExperience` : XP gagnée durant la partie en cours ; seule XP affichée dans le portrait et conservée **intacte** dans `FinalScore` (avec la valeur des butins restants). La part créditée à `TotalExperience` à la clôture est calculée séparément par `usecase.RetainedRunExperience` : Victoire `RunExperience`, Fuite `floor(RunExperience/2)`, Abandon/Mort `0`. `Application.applyRetainedExperienceOnce()` l'applique une seule fois par run via `Player.ApplyPersistentExperience()` (sans toucher `RunExperience`), avant les sauvegardes ; `discardRunExperience()` restaure la progression persistée depuis `runStartStats` (avec `maxSanity`) sans vider `RunExperience`.
  - `TotalComboBonus` : Somme spécifique des points gagnés via le système de combo (informatif, déjà inclus dans `RunExperience`).
  - `Experience` : XP relative au palier courant (`25*level² + 75*level` → `100, 250, 450, 700, 1000, 1350`), boucle `for` dans `GainExperience` ; `LevelUp()` donne `+10` PV max, `+10` Mana max, `MaxSanity` inchangée, et restaure `+5` PV / `+5` Mana / `+5` Santé mentale.
  - **XP / Combo** : `base(difficulté) × comboCount` par appairage (hors pièges) ou fusion, base `{Easy: 1, Normal/Arcade: 2, Hard/Insane: 3}` ; `ComboSystem` est le seul émetteur d'XP de paires, `Player.GainExperience` le seul mutateur (exception explicite : `+500 XP` pour l'énigme de l'obélisque).

- **Mode Arcade** :
  - `IsArcade bool` : Indique si la partie est en mode Arcade (grille unique BiomeDefault, pas de navigation).
  - **SpawnPairs(gridID, pairCount)** : Ajoute des paires de manière progressive. Pool étendu avec toutes les créatures et ressources exclusives de tous les biomes (17 types : 9 créatures + 8 ressources, pièges exclus).
  - **HasValidPair(gridID)** : Vérifie s'il existe au moins une paire valide dans la grille (utilisé pour la détection d'impossibilité).
  - **GridRefilled** : Événement publié lors du remplissage progressif de la grille.

- **Buffs et Protection** :
  - `ImmunityTurns` : Géré dans `Player`, permet de bloquer tous les dégâts. Utilisé par l'effet du Shadowstalker.

- **StatusEffects** (`player/status.go`) : Altérations mentales du joueur
  - `Aphasia`, `Agnosia`, `Ataxia`, `Amnesia`, `Vertigo`
  - Interceptées par le rendu UI pour scrambler les coordonnées/labels des boutons d'action

- **Types d'entités** :
  - `TypeResource` : Ressources récoltables
  - `TypeCreature` : Créatures avec IA. Supporte **8 directions cardinales et ordinales** pour la détection de menace précise.
  - `TypeStructure` : Structures fixes (terriers, etc.)
  - `TypeArtefact` : Objets spéciaux
  - `TypeTrap` : Pièges / tuiles vides. Tirés aléatoirement dans le pool global de population (plus de paires fixes).

```go
// Exemple: Créer un monde et spawner des entités
world := domain.NewWorld()
world.CreateGrid("forest", 6, 6, domain.BiomeForest)
world.SpawnResource("forest", "dreamberry", entity.Position{X: 1, Y: 1})
world.SpawnCreature("forest", "lumifly", entity.Position{X: 3, Y: 3})
```

### 2. Usecase (Actions)

Encapsule les actions joueur en Commandes. Les commandes manipulent les entités et mettent à jour leur état :

```go
revealCmd := &usecase.RevealTileCommand{
    World:         world,
    GridID:        "forest",
    Position:      board.Position{X: x, Y: y},
    FlipDirection: domain.FlipTop,
}
if revealCmd.CanExecute() {
    entity, err := revealCmd.Execute() // Retourne l'entité révélée
}
```

**Commandes principales :**
- `RevealTileCommand` : Révèle une entité, met à jour la position périphérique du joueur.
- `MatchTilesCommand` : Tente d'appairer deux entités identiques de même niveau de cumul. Applique la **Matrice de Dégâts** (pénalité si match invalide ou skip de match valide). Pour le moment, seul l'appairage par similarité est actif.
- `MergeTilesCommand` : Fusionne deux entités identiques normales en une seule version cumulée.
- `DiscardTrapCommand` : Retire un piège révélé isolé pour **3 mana + 1 sanité** (`CanExecute` vérifie la disponibilité des ressources). Déclenché par le bouton `BtnTakeOff` ou le second clic sur le piège.
- `SwitchGridCommand` : Change de grille active.
- `UsePortablePortalCommand` : Active un portail portable pour créer une zone de dégagement et extraire le joueur du plan

### 3. Infrastructure

- **Assets**: Cache d'images, génération de placeholders
  - Génération procédurale des tuiles avec thèmes visuels
  - Thèmes disponibles : Default (bleu-violet), Forest (forestier), Cave (obscur), etc.
  - Motifs visuels différents pour chaque état (`Hidden`, `Revealed`, `Matched`)
  - TODO: Remplacer par des assets finaux avant release
  
- **Loader**: Configuration depuis JSON (avec fallback par défaut)

- **Persistence & ConfigStore**: Persistance séparée des parties et de la configuration générale
  - **Dépôt des Sauvegardes (`Repository`)** :
    - Desktop (`JsonRepository`) : Fichiers `./saves/slot_1.json` à `slot_3.json`.
    - Web (`WebRepository`) : Clés `LocalStorage` `hgc_save_slot_1` .. `3`.
  - **Stockage de Configuration Général (`ConfigStore`)** :
    - Desktop (`JsonConfigStore`) : Fichier `./config.json`.
    - Web (`WebConfigStore`) : Clé `LocalStorage` `hgc_user_config`.
    - Persiste les préférences globales (`UserConfig`) : `TitleButtonsRevealed` (boutons de l'écran titre), `Language`, `TutorialMaxLevel` (niveau maximal débloqué, 1 à 12) et `SelectedSlot` (`selected_slot`, emplacement de profil actif de 1 à 3).
    - L'activation d'un profil depuis le menu met à jour `SelectedSlot` et sauvegarde immédiatement `UserConfig`; au démarrage, cette valeur est restaurée dans `PersistenceManager`.
    - Le menu profil active un emplacement depuis tout le cadre sans lancer de partie; le bouton `LANCER`, centré horizontalement et verticalement dans sa zone, lance une partie sur cet emplacement et le persiste comme sélection active.
    - Sur un emplacement sans sauvegarde, `LANCER` retourne l'action de création et ouvre la sélection de difficulté avant le démarrage. Une partie Arcade ne crée pas de sauvegarde Aventure et ne persiste pas une difficulté dans l'emplacement sélectionné.
    - Le bouton principal Aventure de l'écran titre charge l'emplacement persistamment sélectionné plutôt que le dernier emplacement modifié.
    - Une victoire ou une fuite Aventure conserve la progression du joueur dans le slot actif (XP retenue complète sur victoire, `floor(RunExperience/2)` sur fuite). Au chargement d'une partie Aventure, le niveau est restauré (`MaxHealth = 100 + 10*(level-1)`, `MaxMana = 100 + 10*(level-1)`, `MaxSanity = 100`) et les jauges sont remises à leur maximum. `captureRunStart()` est appelé avant la génération du monde.
    - `MERGE` est retiré du rendu et des tests tactiles tant que le mécanisme n'est pas débloqué.
    - Permet de conserver les réglages utilisateur indépendamment de la suppression des emplacements de sauvegarde de partie.


### Paramètres de Difficulté Étendus

La structure `DifficultySettings` (dans `domain/meta/difficulty.go`) inclut désormais :

```go
type DifficultySettings struct {
	PreviewDuration    float64 // Durée d'affichage de la prévisualisation (s)
	PreviewRatio       float64 // Part des tuiles montrées (1.0 = 100 %, 0.5 = moitié)
	NavThreshold       float64 // % de paires pour ouvrir les sorties
	TurnTimerDuration  float64 // Durée max du timer par tour (s)
	MaxSafeReveals     int     // Nb révélations sûres par tuile créature avant agressivité 100%
	AggressionMult     float64 // Multiplicateur global d'agressivité (conservé, non appliqué)
}
```

| Niveau   | Timer | Preview | PreviewRatio | NavThreshold | MaxSafeReveals | Attaque à la | AggressionMult | PairManaCost | PairXP |
|----------|-------|---------|--------------|--------------|----------------|--------------|----------------|--------------|--------|
| Easy     | 15.0  | 5.0s    | 1.0          | 0.5          | 3              | 4e           | 0.5 (inactif)  | 3            | 1      |
| Normal   | 10.0  | 3.0s    | 1.0          | 0.6          | 2              | 3e           | 1.0 (inactif)  | 2            | 2      |
| Hard     | 5.0   | 1.0s    | 1.0          | 0.7          | 1              | 2e           | 1.5 (inactif)  | 1            | 3      |
| Insane   | 5.0   | 1.0s    | 0.5          | 0.8          | 0              | 1re          | 2.0 (inactif)  | 1            | 3      |

La conversion en ticks utilise 60 FPS : `int(PreviewDuration * 60)`. Quand `PreviewRatio < 1.0`, les tuiles révélées sont choisies par `SelectPreviewTiles(gridID, grid, ratio, seed)` : tri déterministe par hash FNV de la position, puis prefix de taille `round(n * ratio)`. Le seed est dérivé de l'ID de grille, ce qui évite tout scintillement entre frames. Seules ces tuiles sont masquées à la fin du délai.

**Logique MaxSafeReveals** : Chaque révélation manuelle d'une créature ajoute `100 / (MaxSafeReveals + 1)` % d'agressivité à **cette entité uniquement** (aucune agressivité de base, aucun facteur, aucun partage entre congénères). À 0 (Insane), 1 clic = 100 % = attaque immédiate à la fin du flip.

---

### Time Scaling (Gestion Dynamique du Temps)

Le `TurnTimer` adapte sa vitesse selon le contexte dans `Engine.UpdateFrame(dt)` :

| Condition | Time Scale | Comportement |
|-----------|------------|--------------|
| **Grille vide** (aucune Resource/Creature) | 0.0 | Timer **arrêté** (`Stop()`) |
| **Prévisualisation active** (`PreviewSystem.IsPreviewActive`) | 0.0 | Timer **suspendu** : ni décrémenté ni arrêté, il reprend là où il en était |
| **Animation active** (`World.ActiveAnimationCount > 0`) | 0.5 | Timer **ralenti 50%** |
| **Normal** | 1.0 | Vitesse normale |

**Priorité** : Grille vide / Prévisualisation > Animation > Normal.

**Implémentation** :
- `World.ActiveAnimationCount` : Incrémenté par `AnimationStarted`, décrémenté par `AnimationEnded` (handlers dans `BoardRenderer.SubscribeToEvents`).
- `PreviewSystem.IsPreviewActive(gridID)` : Vérifie `previewTimers[gridID] > 0`.
- `PreviewSystem.PreviewProgress(gridID)` : fraction restante `ticks restants / total`, bornée dans `[0,1]`, utilisée par la jauge des boutons (palette cyan, puis ambre sous 0.25).
- `PreviewSystem.HidePreview(world, gridID)` : arrêt anticipé idempotent, masque immédiatement les tuiles sélectionnées. Exposé via `Engine.HidePreview`, `IsPreviewActive` et `PreviewProgress`.
- `PreviewSystem.previewEntities` : le masquage suit les **identifiants d'entités** et non les positions mémorisées ; une entité déplacée pendant l'aperçu est donc retrouvée à sa case courante et bien masquée. Dans la zone de départ, les `start_portal` sont enregistrés dans ce lot et passent en `Hidden | Blocked` à la fin du délai de 2 s (verrouillage restauré).
- Détection grille vide : Aucune entité `TypeResource` ou `TypeCreature` sur la grille actuelle.

---

### Correction : Toxicité Locale

Le `ToxicitySystem` (Priority 6) ne vérifie maintenant que la **grille actuelle** (`world.CurrentGridID`) au lieu de `world.GridOrder`. Les Dreamberries stade 4 sur d'autres grilles ne causent plus de dégâts de poison.

---

### Correction : Déclencheurs de Mouvement par Grille

Le `CreatureMovementSystem` filtre maintenant les déclencheurs par grille :

- **Nouveau struct** `RevealedTile{Position, GridID}` stocke la grille de chaque révélation.
- `TriggerOnReveal` : Ne se déclenche que si révélation sur **même grille** + même position.
- `TriggerOnEcho` : Ne réagit qu'aux révélations sur **même grille**.
- `TriggerProximity` : Ne calcule la distance que pour les révélations sur **même grille**.

Cela corrige le bug où les Stone Wardens (et autres) bougeaient dans toutes les grilles quand le joueur révélait une tuile aux mêmes coordonnées ailleurs.

---

### Génération du monde (LayoutGenerator)

Le `LayoutGenerator` (`internal/domain/board/generator.go`) est responsable de la création structurelle du monde (Dream Plane) : un réseau de zones interconnectées selon la difficulté choisie.

#### Moment de génération

Le monde n'est plus généré au lancement de l'application (`NewApplication`). L'appel à `setupGrids()` y a été désactivé. La génération a lieu uniquement au démarrage de chaque partie :

- `StartGameWithSlot()` : appelle `World.GenerateLayout("dream_plane_1")`
- `StartArcadeGame()` : appelle `World.GenerateArcadeLayout("arcade_plane")`

Ensuite `StartGame()` peuplement les grilles via `spawnInitialEntities()` (structures + remplissage aléatoire).

#### Tailles de grilles par difficulté

Les tailles sont définies explicitement par `getZoneSizes()` (liste triée par surface croissante) :

| Difficulté | Tailles possibles (largeur × hauteur) |
|------------|---------------------------------------|
| Easy | 3×3, 3×4, 4×3, 4×4 |
| Normal | 3×4, 4×3, 4×4, 4×5, 5×4 |
| Hard | 4×5, 5×4, 5×5, 5×6, 6×5, 6×6 |
| Insane | 6×6 uniquement |

#### Garde-fou d'extension (`min(Level, worldsCleared)`)

`CalculateWorldExtension(difficulty, worldsCleared, playerLevel)` borne strictement l'extension du chemin principal à `min(max(0, min(playerLevel, worldsCleared)), cap)` (`cap = (maxPathZones - base) / coeff` avec `maxPathZones = 40`), en tenant compte des grilles `3×3..6×6`, des 1 à 2 impasses et de la minimap `9×9` (`findAvailableDirectionAndCoords` + repli sur la dernière zone si saturation). `World.GenerateLayout` transmet `Player.Stats.Level`, restauré et capturé par `captureRunStart()` avant la génération.

#### Progression du départ vers l'arrivée

Sur le chemin principal, la taille des grilles augmente progressivement avec la position dans le parcours (`pickSizeProgressive`). Plus le joueur avance vers la zone finale, plus les grilles sont grandes.

La zone de départ et la zone finale restent fixes à **6×6** pour accueillir les portails.

#### Impasses

Les chemins secondaires (impasses) ne sont jamais créés sur la zone de fin (`EndZoneID`). Leur taille suit la progression croissante vers la zone de fin : `addDeadEnds` attribue la **taille minimale** (`sizes[0]`) à toute impasse dont le parent est `StartZoneID`, et reprend sinon les dimensions de la zone parente (elle-même issue de `pickSizeProgressive`).

---

### Séquence des structures (Dolmen / Obélisque)

Le `StructureFlipSystem` (`internal/domain/structure_flip_system.go`) gère le basculement séquentiel des structures dans les zones de portail.

#### Zone de départ (dolmens)

Une seule fois par partie, si le joueur passe un tour dans la zone de commencement, les 4 tuiles dolmen basculent l'une après l'autre (révélées → cachées) dans un ordre aléatoire avec un sens de bascule aléatoire. Le basculement neutre (`FlipCenter` / `SlopeFlat`) est exclu de la séquence.

- Le séquençage est géré par l'EventBus via `StructureFlipSystem.UpdateFrame()` (un dolmen toutes les 30 frames ≈ 0,5s)
- Après la séquence, les 4 dolmens sont bloqués (`Blocked`) et ne peuvent plus être pivotés par le joueur
- La séquence (ordre des positions + sens de bascule) est stockée dans `World.DolmenSequence` pour comparaison ultérieure

#### Zone de fin (obélisques)

Les 4 tuiles obélisque sont générées face révélées. Le joueur les fait basculer face cachée une par une.

Quand les 4 obélisques sont basculés, les boutons contextuels du Playmat changent :
| Bouton | Label normal | Label proposition |
|--------|-------------|-------------------|
| MATCH | MATCH | CAST |
| MERGE | MERGE | CAST |
| SKIP | SKIP | ABORT |
| TURN | TURN | ABORT |

- **CAST** : compare la séquence du joueur (`ObeliskSequence`) avec la séquence des dolmens (`DolmenSequence`). Si correspondance exacte (même ordre des positions + mêmes sens de bascule) → **+500 XP** et les obélisques sont bloqués (**exception explicite** à la règle « appairages + fusions » : `World.VerifyObeliskSequence` appelle `Player.GainExperience`). Sinon → coût en mana croissant (20 + 10 par tentative) et les obélisques sont ré-révélés face visible.
- **ABORT** : annule la tentative et réinitialise la séquence.
- Les obélisques ne rentrent jamais dans `tilesFlippedThisTurn` et ne déclenchent pas les boutons Match/Merge normaux.

#### Protection des structures

Les structures dolmen et obélisque sont exclues de `HideAllUnmatchedTiles`, `hideRevealedTiles`, `hideAllTilesInGrid`, `SkipTurnCommand`, `hideEntityOnFail`, `MergeTilesCommand` et `hideEntityOnFailMerge`. Elles ne sont jamais cachées automatiquement à la fin du tour.

---

### Système d'internationalisation (i18n)

Le système i18n (`internal/ui/i18n/manager.go`) permet de traduire l'interface utilisateur dans plusieurs langues. Les dictionnaires sont stockés dans `internal/infrastructure/assets/locales/` sous forme de fichiers JSON embarqués via `//go:embed`.

#### Changement de langue

Un sélecteur de langue est disponible sur l'écran titre (`internal/ui/renderer/title_screen.go`). Il affiche un bouton drapeau en bas à droite de l'écran. Un clic ouvre une fenêtre modale avec les drapeaux des langues disponibles (générée dynamiquement via `i18n.Default.AvailableLanguages()`).

Le choix de langue est persistant : il est sauvegardé dans la configuration utilisateur (`UserConfig.Language`) et restauré au lancement de l'application via `setupUserConfig()` dans `internal/app/app.go`.

#### Événement de changement de langue

L'événement `LanguageChanged` (`internal/domain/event/event.go`) est publié lorsque la langue change. Les composants peuvent s'y abonner pour invalider leurs caches de traduction (ex: le cache des messages de butin dans `hud.go`).

#### Gestion des messages de butin

Les messages des capacités de butin (`internal/usecase/loot_abilities.go`) utilisent désormais des clés i18n (`loot.*`) avec des arguments, au lieu de chaînes figées. Le HUD (`internal/ui/hud/hud.go`) génère le texte final via `fmt.Sprintf(i18n.T(key), args...)` avec un cache invalidé automatiquement lors du changement de langue.

#### Boutons de fermeture unifiés

Toutes les fenêtres modales utilisent désormais un bouton de fermeture identique : un **carré rouge avec un "X" blanc** en haut à droite, dessiné par `drawCloseButton` dans `helper_hud.go`. La fermeture peut se faire par clic sur le bouton ou par clic hors de la fenêtre.

---

### Mode Arcade

Le mode Arcade est un mode de test rapide qui utilise une grille unique de type **BiomeDefault** (6x6) sans zone de départ/arrivée ni portail portable.

#### Fonctionnalités
- **Pool étendu** : Toutes les créatures et ressources exclusives de tous les biomes (Forest, Cave, Swamp, Desert) sont incluses, soit **17 types** au total (9 créatures + 8 ressources, pièges exclus).
- **Isolation de la difficulté** : `Application.saveableDifficulty()` renvoie `""` en Arcade (aucun `SaveCurrentGame` / `HandleDeath`), `StartArcadeGame()` et le bouton Arcade effacent `tempDifficulty`, F1–F4 (`Handler.setDifficulty`) et la section difficulté F12 sont ignorés quand `IsArcade`, et `ReturnToMenu()` restaure sans écriture la difficulté du profil Aventure.
- **Progressive Spawn** : Le mode commence avec **1 paire** initiale. Ensuite, aucune nouvelle tuile n'apparaît **tant qu'une paire légale (match ou fusion) existe** (pièges exclus) ; dès qu'il n'y en a plus, `finishArcadeTurn` déclenche `SpawnPairs(gridID, SpawnLevel)` avec un tirage aléatoire de paires distinctes (17 types, sans favoriser le type d'un survivant cumulé), puis revérifie la faisabilité. Les matchs **et** les fusions comptent comme des paires dans `MatchesSinceLastLevel` / montée de `SpawnLevel` (`TileMerged` est traité par `EventBus.ProcessQueue()` avant `OnSuccess`, comme `TileMatched`).
- **Détection d'impossibilité** : `HasValidPair` regroupe les entités créature/ressource par **`(MatchID, CumulationLevel)`** (appairage ou fusion légal, pièges exclus). Si aucune paire n'est possible après le spawn de sécurité (grille pleine) ou si le **mana tombe à zéro** (le joueur ne peut plus former de paire), la partie se termine immédiatement (Game Over). `IsNavigationOpen` retourne `false` en Arcade (aucun plateau de navigation, aucun log `[NAVIGATION]`).
- **Prévisualisation des nouvelles tuiles** : `SpawnPairs()` enregistre les positions dans `World.LastSpawnedTiles` et appelle `Engine.PreviewSpawnedTiles()`. Le lot est révélé puis masqué après la durée effective de prévisualisation (3 s en Arcade pour `fair`, 0,8 s pour `brave`, avec override F12). Si un lot est déjà actif, les positions sont fusionnées et le timer redémarre. Les tuiles nées de la propagation (`PropagationSystem`) ne sont pas concernées. Les boutons affichent `Cacher`/`Hide` avec la jauge cyan→ambre, et un End Turn/Skip clôt l'aperçu via `HidePreview()`. `SpawnPairs()` appelle `World.ClearPlayerPosition()` avant le spawn : `RevealAttackSystem.onAnimationEnded` peut toujours signaler une créature excédée, mais `triggerRevealAttack` ne trouve pas de cible et n'applique aucun dégât.

#### Pool de Spawn (Arcade)
| Type | Catégorie | Biome d'origine |
|------|-----------|-----------------|
| Lumifly | Créature | Global |
| Shadowstalker | Créature | Global |
| Stonewarden | Créature | Global |
| Flutterwing | Créature | Global |
| Fleeing Sprite | Créature | Global |
| Moss Monkey | Créature | Forêt |
| Specter | Créature | Grotte |
| Echo Hound | Créature | Marais |
| Burrower | Créature | Désert |
| Dreamberry | Ressource | Global |
| Moonstone | Ressource | Global |
| Whispering Herb | Ressource | Global |
| Crystal Shard | Ressource | Global |
| Moss Truffle | Ressource | Forêt |
| Void Bloom | Ressource | Grotte |
| Echo Crystal | Ressource | Marais |
| Sand Core | Ressource | Désert |

#### Événement GridRefilled

L'événement `GridRefilled` est publié lors du remplissage progressif de la grille en mode Arcade :

```go
GridRefilled  // payload: grid_id, pair_count
```

#### Fonctions de Spawn
- **SpawnPairs(gridID, pairCount)** : Ajoute au hasard `pairCount` paires Niv.0 de types distincts (sans apparition partielle ni ciblage d'un survivant cumulé). Utilise le pool étendu avec toutes les créatures et ressources exclusives.
- **HasValidPair(gridID)** : Vérifie s'il existe au moins une paire légale (2 entités créature/ressource de même `MatchID` et même `CumulationLevel`, pièges exclus) ; utilisé pour bloquer le spawn tant qu'une paire est jouable et pour la détection d'impossibilité.

#### Pool de Spawn
Le pool de spawn pour le mode Arcade inclut toutes les créatures et ressources exclusives de tous les biomes :

```go
func buildArcadePool() []entity.Type {
    return []entity.Type{
        // Créatures globales
        entity.TypeLumifly, entity.TypeShadowstalker, entity.TypeStonewarden,
        entity.TypeFlutterwing, entity.TypeFleeingSprite,
        // Créatures exclusives
        entity.TypeMossMonkey, entity.TypeSpecter, entity.TypeEchoHound, entity.TypeBurrower,
        // Ressources globales
        entity.TypeDreamberry, entity.TypeMoonstone, entity.TypeWhisperingHerb, entity.TypeCrystalShard,
        // Ressources exclusives
        entity.TypeMossTruffle, entity.TypeVoidBloom, entity.TypeEchoCrystal, entity.TypeSandCore,
        // Pièges
        entity.TypeTrap,
    }
}
```

---

### Système de Portail Portable

Le portail portable permet au joueur d'extraire rapidement du plan actif. Ce système gère :

#### Recherche de Zone de Dégagement (3x3)

```go
// Trouve la zone 3x3 sans structure générant le moins de dégâts
// (aucune entité ni obstruction si possible) — utilisée en priorité
pos, ok := world.findBest3x3DeploymentArea(gridID)

// Cherche une zone 3x3 sans structure/obstruction (repli)
pos, ok := world.FindAvailable3x3DeploymentArea(gridID)
```

En Aventure, le déploiement reste **automatique sur la zone 3×3 la moins coûteuse** (`Handler.AutoDeployPortablePortal()` → `UsePortablePortalCommand` avec `Center = (-1,-1)`, timer d'extraction de 5 s), sans ciblage manuel de case ni aperçu au curseur. Avec du mana, le joueur **sélectionne puis active** le butin portail portable comme les autres butins (1ᵉʳ clic = sélection, 2ᵉ clic = activation) ; à **mana zéro**, `Application.autoDeployPortablePortalOnZeroMana()` (appelé chaque frame en état `playing`) déclenche le même déploiement sans clic pour éviter tout blocage (aucun Match possible à 0 mana). Le garde `IsVictoryTimerActive()` empêche un second déploiement.

#### Déploiement du Portail et Effet Séisme

Lors du déploiement (`DeployPortablePortalAt`), la méthode `clear3x3DeploymentArea` est appelée systématiquement. Elle retire **toutes** les entités de la zone 3x3 (9 cases centrées sur le portail) pour garantir une zone de sécurité visuelle et logique.

#### Pénalités (Rêve Brisé + Taxe Butin)

Si la zone 3x3 contient **des entités** (ressources, créatures, structures) :
- **5 dégâts** au joueur (`applyDreamBreachPenalty` - Rêve Brisé)
- **Taxe Butin 50%** : suppression aléatoire de la moitié de l'inventaire (`applyPortablePortalLootTax`)

La détection utilise `hasEntitiesIn3x3Area()` et `is3x3DeploymentAreaClear()` (entités et obstructions). Le mode `forced` est calculé sur la zone réellement choisie, y compris en déploiement automatique ; la **taxe butin n'est appliquée que si `forced` est vrai** (une zone vide ne coûte ni vie ni butin). À la clôture en `Fuite`, une pénalité distincte porte uniquement sur l'XP conservée (`RetainedRunExperience = floor(RunExperience/2)`, sans butin) ; `FinalScore` conserve `RunExperience` intacte + la valeur des butins restants.

#### Feedback Graphique (Vortex)

Un shader spécial `vortex.kage` est déclenché par l'application (`app.go`) lorsque le portail est actif (`IsVictoryTimerActive`). Le shader utilise les coordonnées réelles du portail (via `GetTileCenter`) pour ancrer la distorsion. Fonctionne sur **toutes les grilles** (pas seulement zones de départ/arrivée).

#### Aperçu au Curseur (Prévisualisation)

Le rendu `RenderPortalPlacementPreview` reste disponible pour le débogage, mais le déploiement en jeu est automatique et choisit la zone 3x3 sans entité ni obstruction dès qu'elle existe (0 dégât, 0 taxe).

#### Activation via Commande

```go
cmd := &usecase.UsePortablePortalCommand{
    World:  world,
    GridID: "forest",
    Center: board.Position{X: 3, Y: 3}, // Position du centre, ou négatif pour auto
}
if cmd.CanExecute() {
    err := cmd.Execute()
}
```

Le système valide que :
- Le centre est valide (`isValid3x3DeploymentCenter` : au moins 1 case des bords)
- Le joueur possède un portail portable en inventaire
- La grille cible existe

#### Nettoyage État (Redémarrage)

`ResetGameState()` désactive `portablePortalMode` pour éviter les fuites d'état entre parties.

### Correspondance Inter-Zones (Cross-Zone Matching)

Le jeu supporte maintenant l'appariement de tuiles situées sur **grilles différentes** (ex: zone de départ + zone intermédiaire).

#### Architecture

- **Handler** : `revealedEntities []string` stocke les **entity IDs** (stables à travers les rotations de grille) au lieu de positions. `revealedGridIDs []string` parallèle stocke la grille d'origine par tuile révélée.
- **Commande** : `MatchTilesCommand` a un champ `GridID2` (optionnel, défaut = `GridID`).
- **Exécution** : `processMatchAttempt()` résout les positions depuis les entity IDs via `h.world.Entities.Get()` au moment de l'usage.
- **Événements** : `TileRevealed` et `TileMatched` incluent `grid_id` pour le rendu.

#### Skip Inter-Zones

`processSkip()` utilise aussi les `revealedGridIDs` pour vérifier les paires valides manquées sur grilles différentes et appliquer les pénalités (dégâts créatures / mana ressources).

### Traces de Pas (Footsteps)

Système de traces visuelles laissées par le joueur et les créatures lors de leurs déplacements.

#### Position du Joueur (Optionnelle)

La position du joueur sur le plateau de jeu est désormais **optionnelle** (`*entity.Position`, `nil` = indéterminée), distincte de `playerOnBoard` (présent sur le tapis).

- Quand le joueur retourne **0 tuile** durant un tour, sa position sur le plateau de jeu est indéterminée (`nil`) : il est bien présent sur le tapis mais sans position de jeu forcée.
- Aucun emplacement d'empreinte ni position de jeu n'est forcé dans ce cas.
- Les changements de grille/zone (`SwitchGridCommand`, `SwitchZoneCommand`) placent le joueur sur le tapis (`playerOnBoard = true`) mais ne forcent plus sa position sur le plateau de jeu.

#### Types de Traces

| Type | Calque | Position | Description | Persistence |
|------|--------|----------|-------------|-------------|
| **Boue (Mud)** | Under | Interstice entre cases | Orientée selon direction mouvement | 1 tour |
| **Herbe Brisée** | Under | Case d'origine | Marque le départ | 1 tour |
| **Griffures** | Over | Case destination | Impact (calque supérieur) | 1 tour |
| **Empreintes (joueur)** | Normal | Bord extérieur de la tuile cliquée | Simule passage au sol | Remplacé index par index |
| **Empreintes (nav)** | Over | Bord intérieur du plateau de navigation | Orteils vers le jeu (arrivée) / vers l'extérieur (départ) | 1 tour seulement |
| **Intent Beam** | Over | Entre créature et cible | Rouge = attaque, Blanc = menace | 1 tour |

#### Gestion

- **Entité `Track`** : Champs `OffsetX`, `OffsetY`, `Angle` + `CreatedTurn` (tour de création, 0 = orteils vers la droite par défaut pour l'asset d'empreinte).
- **Empreintes de navigation (`nav_footprints`)** : Type dédié réutilisant le sprite d'empreinte existant (pas de duplication d'asset). Placement centré côté intérieur entre les 2 tuiles du domino de navigation.
  - **Arrivée sur le tapis** : orteils orientés vers le plateau de jeu (côté intérieur).
  - **Départ du tapis** : orteils orientés vers l'extérieur (sortie/navigation).
  - **Pas de persistence** entre les tours ni entre les zones (`CreatedTurn == world.Turn` et `GridID == CurrentGridID` pour l'affichage).
- **Empreintes du plateau de jeu** : Remplacement progressif par index pendant le tour en cours (1re tuile retournée = remplace la 1re empreinte du tour précédent ; 2e tuile = remplace la 2e). En fin de tour, seules les anciennes empreintes non remplacées sont supprimées.
- **Trace d'impact d'attaque** : À la fin d'une animation d'attaque réussie (`AnimationEnded` avec `animation_type == "attack"` et `hit_target` présent), `World.initListeners` enregistre immédiatement une trace persistante `"intent_beam"` (durée 3 tours) vers le bord du joueur. Si `hit_target` absent/nil (attaque qui ne touche pas) ou si le joueur n'a pas de position déterminée (`playerPosition == nil`), aucune trace n'est créée.
- **Fraîcheur au rendu** : Les empreintes créées le tour précédent (`CreatedTurn < world.Turn`) sont rendues avec `alpha = 0.5` (plus discrètes), les fraîches (`CreatedTurn == world.Turn`) avec `alpha = 1.0`.
- **FIFO max 2** : `footstepTrackIDs []string` dans Handler — l'ancienne est supprimée quand on dépasse 2.
- **Nettoyage tour** : `ClearFootsteps()` appelé dans `OnTurnEnd` callback.
- **Indicateur de position** : `DrawPlayerPosition()` — dessine l'empreinte de position du joueur UNIQUEMENT si `HasPlayerPosition()` est vrai (position déterminée sur le plateau).

### Navigation entre les zones (plateaux de navigation)

Le jeu supporte la navigation entre plusieurs tapis de jeu (zones) via des **plateaux de navigation** composés chacun de 2 tuiles (domino), disposés sur les 4 bords du playmat (Nord, Sud, Est, Ouest).

#### Flux de navigation (2 clics depuis une voie fermée)

| Clic | État | Action |
|------|------|--------|
| 1 | Voie fermée (tuiles cachées) | Retour simultané des 2 tuiles du plateau + match immédiat → voie ouverte |
| 2 | Voie ouverte (tuiles appairées) | Changement de tapis de jeu |

#### Zone de départ ouverte par défaut

Sur le tapis de jeu de commencement (`StartZoneID`), les plateaux de navigation sont ouverts par défaut (`NavigationForcedOpen = true` + `ExitsState[dir] = Revealed|Matched` pour les 4 directions). Le joueur peut quitter cette zone immédiatement en un seul clic, sans étape d'ouverture préalable.

#### Signaux visuels (sans texte)

Pour aider le joueur à identifier les plateaux de navigation navigables :

| Signal | Quand | Description |
|--------|-------|-------------|
| **Inclinaison au survol (tilt)** | Curseur sur une tuile de sortie | La tuile s'incline légèrement en 3D (levier), activé dès que `IsNavigationOpen()` est vrai |
| **Bordure englobante** | Curseur sur l'une des 2 tuiles | Cadre coloré autour des 2 tuiles réunies (domino), pas seulement une tuile isolée |
| **Halo pulsant** | Voie ouverte | Cercle doux qui pulsation autour du centre du plateau de navigation |
| **Variation de couleur des flèches** | Voie ouverte | La demi-flèche change de couleur (vert → bleu → ambre) en cycle via `navPulseTime` |
| **Assombrissement de la zone** | Zone de départ + voie ouverte | Overlay sombre sur le reste du tapis pour mettre en retrait le non-essentiel |

#### États des tuiles de sortie

Chaque sortie a 2 tuiles avec des états `TileState` (`Hidden`, `Revealed`, `Matched`, `Blocked`). Les états possibles :
- `Hidden\|Blocked` : Scellée, non accessible
- `Revealed` : Révélée, en attente de sa paire
- `Revealed\|Matched` : Appairée, voie ouverte, navigable

#### Animations d'ouverture

Lorsqu'une voie est ouverte (sur la zone de départ ou après match), l'événement `NavigationOpened` est publié et déclenche `triggerSealingAnimation(gridID, dir, false)` dans le handler, qui anime le basculement des 2 tuiles de la sortie vers l'état ouvert avec un effet de flip 3D.

#### Orientation des demi-flèches

L'asset de base (`generateTileExit`) est une demi-flèche "haut-droit" (flèche pointant vers le haut, moitié droite). Chaque case du domino affiche la bonne moitié orientée vers l'extérieur, via des transformations D4 appliquées aux UV :

| Direction | Index | Transformation D4 | Rendu visuel |
|-----------|-------|-------------------|--------------|
| North | 0 | `TransMirrorH` | Flèche haut, côté gauche |
| North | 1 | `TransIdentity` | Flèche haut, côté droit **(référence validée)** |
| South | 0 | `TransRot180` | Flèche bas, côté gauche (après échange) |
| South | 1 | `Compose(TransRot180, TransMirrorH)` | Flèche bas, côté droit (après échange) |
| East | 0 | `Compose(TransRot180, Compose(TransRot90, TransMirrorH))` | Flèche droite, côté haut (roté 180°) |
| East | 1 | `TransRot90` | Flèche droite, côté bas |
| West | 0 | `TransRot270` | Flèche gauche, côté haut |
| West | 1 | `Compose(TransRot90, TransMirrorH)` | Flèche gauche, côté bas |

Variantes de couleur générées pour l'animation : `tile_exit_green_*`, `tile_exit_blue_*`, `tile_exit_amber_*`.

### 4. UI

Le jeu utilise une résolution logique fixe de **1280x720**. L'interface est divisée en plusieurs zones gérées par le `HUD` :
- **`ui/layout.go`** : Constantes de disposition et types UI partagés (ex: `TileActionState` pour les cadres d'action).
- **Portrait** (270x270) : Affiche les statistiques du personnage, les contrôles (CLIC / H / F12, sans les rappels WASD et SPACE) et le contenu dynamique de la zone. En bas du cadre (baseline `PortraitH - 12`), `HUD.objectiveText()` affiche `objective.change_zone` en zone de commencement ou zone vide, `objective.leave_plane` en zone de fin, et sinon `objective.pairs` (seuil de paires + progression `d/X`), calculés par `World.RequiredPairsForNavigation()` ; `World.InitObjectivePairTarget()` fige `Grid.ObjectivePairTarget` à l'entrée de la zone (`SetCurrentGridFrom`) avec `ceil(NavThreshold * N / (1 + NavThreshold))` (`N = remaining + 2 * MatchedTargetsCount`), si bien que propagation et changement de difficulté n'altèrent pas l'objectif en cours de zone Aventure. En **Arcade** uniquement (grille unique sans changement de zone, `NavigationForcedOpen = false` et plateaux `Hidden|Blocked`), `InitObjectivePairTarget()` fixe le seuil aux paires disponibles (`(créatures + ressources) / 2`, pièges exclus) et `SpawnPairs()` remet `MatchedTargetsCount` à 0 puis réévalue le seuil à chaque ajout de paires ; ni un appariement de 2 pièges ni un retrait individuel (`DiscardTrapCommand`) ne font monter `MatchedTargetsCount` (paire initiale, +2 après match/merge, refill) ; la propagation seule ne modifie ni l'un ni l'autre entre deux spawns. Le seuil n'est pas plafonné à `done`, ce qui permet d'afficher `4/3`, `5/3`. `MatchedTargetsCount` vaut +1 par match ou fusion de 2 tuiles (pièges exclus) : c'est la somme des paires faites par appairage **et** par fusion. Dès que `ObjectivePairTarget >= 0`, `World.IsNavigationOpen` ouvre la zone exactement quand `MatchedTargetsCount >= ObjectivePairTarget` (`5/5 paires`, sans paire supplémentaire même si le joueur ne fait que des fusions de cumulés ou que des ressources se propagent) ; le repli sur le ratio dynamique (`countRemainingPairable`, qui exclut les entités cumulées et `Matched`) ne s'applique qu'aux grilles sans objectif figé. La transition publie `NavigationOpened` / `NavigationClosed` via `PublishImmediate` avec un log console `[NAVIGATION] La zone ... est désormais libre d'accès ! (d/X paires)` et `[NAVIGATION] Ouverture des plateaux sur ... : [directions]`. L'infobulle de la minicarte (`Provider.minimap()`) compte les plateaux de navigation révélés **et connectés** dans `DreamPlane.Connections` (1 par direction, pas 1 par tuile).
- **Inventaire** (270x420) : Grille 3x4 pour les objets récoltés.
- **Playmat** (700x700) : Zone centrale contenant le plateau de jeu (525x525), les boutons d'action et les indicateurs de sortie.
- **Gauges** (270x420) : Barres verticales de Santé, Mana et Santé Mentale.
- **Minimap** (270x270) : Carte interactive du Plan de Rêve.
- **Atlas des Assets** : Fenêtre modale (T) paginée pour le debug visuel. Utilise un système de boutons pour la navigation et la fermeture. Inclut les tuiles de fusion `tile_cumul_1` et `tile_cumul_2` (niveaux 1 et 2 sans entité), générées par `assets.GenerateCumulTile` à partir de la géométrie partagée `assets.CumulBorderPolygon`. `internal/ui/hud/atlas.go` est la source unique des entrées (`atlasAssets`, `atlasResourceStages`, géométrie de grille) partagée par `renderAssetsWindow` et `HandleClick` : un clic dans le cadre d'une icône d'entité bascule `h.atlasAltSide[imgKey]` (Recto ↔ AltSide via `atlasResolveImage` → `GetCreatureAltIcon` / `GetResourceAltIcon`), les flèches de stade étant prioritaires ; les tuiles et traces ne basculent jamais.
- **Plein Écran** : Le jeu supporte le mode plein écran natif (F11 ou bouton dédié dans le HUD).

Séparation des responsabilités :
- **Renderer**: Dessine le plateau central avec espacement dynamique.
  - **Optimisation des Traces** : `PrepareFrame` (`track_renderer.go`) pré-filtre et met en cache les traces par couche (`Under`, `Normal`, `Over`) et par grille. Le cache est automatiquement recalculé dès que le monde, le tour, la grille active ou `Entities.GetTypeVersion(entity.TypeTrack)` change, assurant le rendu immédiat des traces créées ou supprimées en cours de tour (ex: `"intent_beam"` dès la fin d'une attaque, `footprints`).
  - **Gestion de la Profondeur** : Les zones de messages sont rendues en premier pour être couvertes par les fenêtres modales (Z-indexing logique).
  - **Système de Calques (Depth Illusion)** : Utilise trois strates conceptuelles (**Under**, **Normal**, **Over**).
  - **Calcul Dynamique** : Utilise `getTileCenter` pour aligner parfaitement les strates et les traces dans les interstices, supportant la rotation globale et les variations d'espacement (3x3 à 6x6).
  - **Espaces de Coordonnées** :
    - **Plateau (Board)** : 525x525. Contient les tuiles et les traces.
    - **Tapis de Jeu (Playmat)** : 700x700. Contient le plateau, les boutons et les **Effets Plein Écran** (ex: Scanner de l'Echo Hound).
  - **Barre d'Agressivité** : Sur les créatures révélées (`Aggression > 0`), dessine une barre horizontale (40x4px) en bas de la tuile reflétant la pression issue des révélations de cette entité. Couleur dégradée : Orange (faible) → Rouge (100%). Fond semi-transparent noir.
  - **Harmonisation du survol des boutons** : `internal/ui/palette.go` définit uniquement la palette de **survol** (fond `{60,60,90}` / bordure or `{255,220,100}`, identique au menu Tutoriel) ; les couleurs au repos de chaque écran sont conservées et **aucun bouton inactif** ne change de couleur au survol. S'applique à tous les boutons actifs : écran titre, boutons d'action, profils, difficulté, tutoriel (orientation/retour/niveaux), HUD (dont `M` et `F/W`), boutons de fermeture des fenêtres et console F12.
  - **Bouton plein écran `F/W`** : `internal/ui/fullscreen_button.go` fournit le bouton commun **en haut à droite** (`FullscreenButtonBounds`, position d'origine du HUD) sur tous les écrans (titre, profils, tutoriel, HUD) avec infobulle `tooltip.menu.fullscreen.*` (branchée dans `Application.resolveTooltip`, `updateTutorial` et `drawTutorial`) ; la touche **F11** (`Handler.HandleGlobalShortcuts`, appelée dans `Application.Update`) bascule le plein écran sur tous les écrans, le bouton `M` dispose de l'infobulle `tooltip.menu.menu.*`. La fenêtre de langue (`TitleScreen.LanguageWindowOpen`) masque toutes les infobulles et le survol de l'écran titre.
  - **Infobulles des plateaux de navigation** : `tooltip.KindExit` / `Provider.navigationExit` affichent « Aller à l'Est / au Sud / à l'Ouest / au Nord » avec l'état courant (`tooltip.exit.open` / `closed` / `locked`) ; aucune infobulle si la direction n'est pas reliée à une zone.
  - **Fenêtres modales (`I`, `L`, `H`, `T`, `F12`, `F8`)** : les 6 touches sont centralisées dans `HUD.ToggleModal` (une seule fenêtre à la fois, la même touche ferme, une autre touche bascule directement d'une fenêtre à l'autre ; clic à l'extérieur ferme uniquement la fenêtre). `HUD.drawModalOverlay()` (et `DebugWindow.Render` pour F12) applique le fond sombre `{0,0,0,200}` identique à la fenêtre `T`. Sous modale : `Application.syncModalPause()` suspend le `TurnTimer` et la prévisualisation (`Engine.SetPreviewPaused`, cf. `PreviewSystem.SetPaused` sur le modèle de `TurnTimer.Start/Stop`) et met `dt = 0` ; `HUD.IsModalOpen()` / `debugVisible` bloquent `Input.Update()`, `HandleScroll`, les infobulles, le survol des boutons `M`/`F/W` (`DrawFullscreenButtonWithHover`), et `Handler.SetModalBlocked(true)` supprime les liserés/aperçus du plateau (`renderHighlights`) et efface survol/inclinaison (`ClearPointerStates()`). `Handler.SuppressNextGesture()` (déclenché à la fermeture de modale par clic extérieur ou `X`, et sur la transition de fermeture) neutralise le geste pointeur jusqu'à son relâchement pour qu'aucun clic ne traverse la fenêtre fermée et ne bascule une tuile située derrière.
  - **Fenêtre de bienvenue (`F8`)** : `HUD.ShowWelcome()` / `ToggleModal("WELCOME")` affiche « Bienvenu dans HGC ! Le but du jeu est de faire des paires. » automatiquement lors de la première partie (drapeau persistant `UserConfig.WelcomeShown`) et à chaque appui sur `F8`.
  - **Cadres d'Action** : Rendu des cadres colorés (`StrokeRect` 3px) via `RenderTileActionFrame()` et `RenderExitTileActionFrame()`. Couleurs : Vert (interactive), Rouge (impossible), Orange (indisponible). Cadre permanent sur la 1ère tuile révélée, au survol pour les autres. Les tuiles de sortie (navigation) utilisent la même logique colorée avec `computeExitTileActionState()` : rouge si navigation scellée, orange si tuile révélée en attente de paire, verte si retournable ou navigable.
- **Input**: Capture les événements (clavier, souris, tactile), gère la navigation entre les zones et les raccourcis clavier. 
  - **Unification Cross-Platform** : `GetInteractionPosition()` (tactile prioritaire) à l'appui, `GetReleasePosition()` au relâchement, avec `IsJustPressed()` / `IsJustReleased()` pour une réactivité identique entre Desktop et WASM/Mobile. Aucun clic droit.
  - **Relâchement tactile fiable** : à la frame du relâchement `ebiten.TouchIDs()` est vide et `CursorPosition()` peut valoir `(-1,-1)` ou `(0,0)` ; `GetReleasePosition()` lit `inpututil.TouchPositionInPreviousTick()` pour un touch `just-released`, puis replie sur `touchLastScreenX/Y` (dernière position valide du geste suivi). Un tap dont l'appui et le relâchement arrivent sur la même frame est exécuté sans être perdu. `hasPointerPosition` évite toute action fantôme à l'origine.
  - **Interactions Tactiles** : défilement de l'inventaire par glissement (Drag-to-scroll, seuil 30 px) ; appui long (500 ms) = infobulle en mode utilisation, suppression directe de l'objet en mode suppression, neutralisé sur le X.
  - **Mode suppression par le X** : `ui.DeleteLootButtonRect()` / `ui.IsDeleteLootButtonAt()` (`internal/ui/layout.go`) constituent la source unique de la zone du X qui recouvre géométriquement les slots d'inventaire. `HUD.HandleClick` teste le X avant les slots ; `BoardRenderer.ScreenToGrid` l'exclut de la résolution en case ; `input.Handler` isole le geste démarré sur le X (ni drag, ni appui long, ni action au relâchement). Cycle : X → sélection rouge des objets supprimables → X confirme ; X sans sélection = annulation. Plus de « supprimer tout ».
  - **Cadres d'Action** : Système hybride de feedback visuel sur les tuiles et les sorties de navigation. `computeTileActionState()` évalue l'état d'interaction (vert/rouge/orange) en croisant `isProcessing`, `TileState`, `ImmunityTurns`, animations de mouvement et mana. `computeExitTileActionState()` gère les sorties : rouge si navigation scellée, orange si tuile révélée en attente de paire, verte si retournable ou navigable. Rendu via `RenderTileActionFrame()` / `RenderExitTileActionFrame()` dans le renderer (cadre `StrokeRect` 3px). Cadre permanent sur la 1ère tuile révélée, au survol pour les autres.
- **HUD**: Orchestre l'affichage des informations fixes et des fenêtres volantes (ex: Statistiques des zones).
  - **Système de Messages Défilants**: Gère deux zones de notification indépendantes (**Gauche** et **Droite**) avec des files d'attente prioritaires. Chaque message défile de droite à gauche une seule fois avant de disparaître.
    - **Zone Gauche**: Affiche les messages narratifs et les effets d'utilisation d'objets (ex: "Vous êtes déboussolé.", "Vous toussez du sang.", "La mémoire revient...").
    - **Zone Droite**: Affiche les feedbacks de gameplay immédiats (ex: "CONFRONTATION ! -5 HP", "TOXICITÉ ! -X HP", "AMNÉSIE ! X tours.", "MATCH INVALIDE !").
- **EffectRenderer** (`renderer/effect_renderer.go`) : Gère les shaders globaux via un système de ping-pong buffers (`bufferA`, `bufferB`). L'intensité des effets est couplée dynamiquement à la **Santé Mentale** du joueur.
  - **Gestion sélective** : Supporte l'activation/désactivation individuelle des shaders via `GlobalEffectParams.DisabledShaders`.
  - **Séparation Attack/Biome** : Les shaders sont splités en deux méthodes pour un rendu correct :
    - `ProcessCreatureAttackEffects()` : Blur, Bubble, Vertige, Invert — appliqués **AVANT** le HUD pour ne pas affecter les fenêtres UI.
    - `ProcessBiomeEffects()` : Wave, Heat, Rain, Cave, Vortex — appliqués **APRÈS** le HUD (comportement original).
  - **Quake Shader** : Rendu **AVANT** tous les shaders (comme Scanner/Lumifly).
  - **Lumifly Shader** (`renderer/shader/lumifly.kage`) : Onde lumineuse dorée circulaire avec silhouettes d'entités. Centre calculé via `calculateTileScreenPos` pour un alignement parfait avec les tuiles. Rayon basé sur la diagonale d'une case (`√2`).
  - **Silhouettes sur le Dos** : Chaque tuile affiche la silhouette de son entité sur le dos (alpha variable), utilisée par le shader Lumifly pour les effets de révélation. Les UVs du dos sont transformés par la D4 avec miroir horizontal.

- **Quake Shader** (`renderer/shader/quake.kage`) : Effet visuel de séisme déclenché par le Stonewarden. Utilise un frame buffer 990×990 avec SubImage pour cropper en 700×700. Le ghost snapshot (ancienne orientation) est roté dans le shader et le résultat est nettoyement affiché sur le playmat.
  - **Snapshot** (`playmatSnapshot`) : Capture de 1135×990 (playmat 700×700 placé à x=145, avec 290px supplémentaires à droite) pour préserver la zone de rotation.
  - **Frame Buffer** (`quakeFrameBuffer`) : 1135×990, reçoit la sortie du shader, puis `SubImage` playmat 700×700 affiché à `(PlaymatX, PlaymatY)`.
  - **Uniforms** : `RotationAngle` (Pi/2 ou -Pi/2), `Clockwise` (bool), `GhostSize` [1135,990], `Resolution` [1135,990].
  - **Rendu** : `RenderQuakeOverlay` appelé **AVANT** les shaders globaux (comme Scanner/Lumifly), puis shaders attack, puis HUD, puis shaders biome.

- **Cave Shader** (`renderer/shader/cave.kage`) : Effet d'ambiance oppressive pour le biome grotte. Couplé à la **Santé Mentale** du joueur via le paramètre `Intensity` (0.0 = sane, 1.0 = folie totale).
  - **Obscurité de fond** : Assombrit uniformément l'écran. La torche centrale crée un cercle de lumière dont le rayon rétrécit avec la folie.
  - **Lights HUD** : Cercles de lumière fixes sur les panneaux HUD (Portrait, Inventaire, Jauges, Minimap) calculés via `buildHudLights()`. L'éclairage s'adapte à l'intensité de la folie.
  - **Uniforms** : `Time`, `Intensity`, `Resolution`, `HudLights [16]float` (4 × `[cx, cy, radius, _]`).
  - **Application** : Appliqué dans `ProcessGlobalEffects` via `applyCaveShader()`, après les biomes (wave/heat/rain) et avant les effets créatures.

- **DebugWindow** (`ui/debug/window.go`) : Console de débogage interactive (F12) permettant de modifier les statistiques, la difficulté, et de filtrer les entités spawnables. Contrôle la vitesse de défilement des messages HUD (`MessageSpeed` via `+`/`-`).

- **I18N Manager** (`ui/i18n/manager.go`) : Système d'internationalisation thread-safe (`sync.RWMutex`) avec chargement automatique des dictionnaires JSON embarqués (`internal/infrastructure/assets/locales/en.json` et `fr.json`). Offre la fonction `T(key, args...)` avec support des arguments dynamique et fallback automatique vers la langue par défaut (`en`).
- **TextUtil** (`ui/textutil/textutil.go`) : Package helper centralisant le rendu texte via `text/v2` avec police Go Mono intégrée (via `//go:embed`). Fournit `Draw()`, `MeasureWidth()`, `WrapText()` et `GoTextFace`. `MeasureWidth` est optimisé pour mesurer le nombre réel de runes UTF-8 (`utf8.RuneCountInString`), garantissant un alignement et une largeur précis avec les caractères accentués (`é`, `à`, `ç`, `è`, `ê`). `WrapText` découpe automatiquement les textes longs sur plusieurs lignes pour s'adapter aux variations de longueur entre langues.
- **ActionButtons** (`ui/actionbuttons/manager.go`) : Manager purement réactif qui recalcule à chaque frame l'état des 4 boutons d'action (Match, Skip, Turn, Menu) en fonction du nombre de tuiles retournées et des troubles cognitifs actifs du joueur. 
  - **Aphasia** : Glitch périodique des labels (toutes les 0.5s) et pulsation de taille.
  - **Ataxia** : Mode **Whack-a-mole** dynamique. Les boutons sautent hors de l'écran avant de réapparaître dans un autre coin. Thème Désert appliqué.
  - **Agnosia** : Standardisation totale en Noir & Blanc. Labels forcés sur "BUTTON".
  - **Remplissage Effaceur** : Le timer se remplit de Noir vers Blanc, effaçant visuellement le contenu blanc du bouton à mesure qu'il progresse.
  - **Interaction** : Gère les transformations de coordonnées (scrambling) et l'interpolation pour des mouvements fluides. Coordonne le **Feedback de Coût** vers les jauges du HUD.
  - **Jauges** : les coûts sont affichés en blanc plein et les risques estimés en blanc transparent via les assets `gauge_risk_low` / `gauge_risk_high`, alternés toutes 90 frames (~1,5 s) pour un clignotement plus lent.

### 5. App (Wiring)

Connecte tout ensemble :
```go
app.NewApplication() // Crée world, assets, renderer, input...
```

La couche `App` gère également le choix du dépôt de persistance en fonction de l'environnement (WASM vs Desktop).

La couche `App` gère également le flux de navigation pré-jeu, notamment la **sélection de difficulté** qui est déclenchée lors du clic sur le bouton principal **ADVENTURE** (pour les nouveaux joueurs) ou via le menu de profil. Le second bouton **ARCADE** permet de lancer directement le mode incursion rapide. Le troisième bouton **TUTORIEL** ouvre l'état `domain.StateTutorial`.

- **Disposition des boutons** : la pile centrale de `TitleScreen` (`buttonRect`, `profileButtonRect`, `arcadeButtonRect`, `tutorialButtonRect`) est décalée de +20 px vers le bas (`X = 540..740`, `200 × 50`, `Y = 320 / 380 / 440 / 500`) ; le libellé `menu.change_profile` dessiné par `Application.drawMenu` est aligné à `Y = 425`. Le bouton `Retour` du menu Profils (`SaveMenu.backRect`) occupe exactement la même zone que `TutorialScreen.backBtn` (`X = 30, Y = 30, 120 × 56`). `TitleScreen.ButtonAt`, `SaveMenu.HandleClick` et `TutorialScreen.HandleClick` utilisent ces rectangles pour le clic et le survol.

### Module Tutoriel (`internal/ui/tutorial/`)

- `TutorialManager` : état des exercices, consignes aléatoires non répétées, progression (1 à 12), feedback succès/erreur, ancrage du joueur et effets négatifs. Les niveaux pairs 4 à 12 déclenchent une attaque directionnelle (`HasActiveAttackLevel()`). À partir du niveau 3, la couronne est masquée au lancement et n'est réaffichée que par `RegisterError()` (y compris sur les niveaux avec attaque).
- `Exercise` : tuile centrale unique, animation de flip 3D, zone de menace/impact, lunge d'attaque, couronne d'indications et boutons de sélection de niveau. `attackThreatDirections()` retire le rayon blanc de la direction touchée (remplacé par l'impact rouge), comme le jeu principal. Une seule transition de tour, centralisée dans `Exercise.Update()` (fin de feedback ou fin d'attaque à 25 ticks).
- `TutorialScreen` : écran de sélection de l'exercice avec retour au menu (bouton `BACK` en haut à gauche, même zone que le bouton `Retour` du menu Profils).
- `indicators.go` : calcul des 8 côtés de la couronne (`CrownLayout`), correspondance `ZoneResult` / `ZoneFlip` / `FlipToSide`. Les flèches sont informatives : le flip est choisi en cliquant sur la tuile.
- `UserConfig.TutorialMaxLevel` : niveau débloqué persisté (callback `OnMaxUnlockedLevelChanged`) et restauré au démarrage. 3 succès consécutifs débloquent le niveau suivant **sans arrêter les exercices**.

| Niveau | Effet | Attaque |
|--------|-------|---------|
| 1 à 3 | aucun | non |
| 4 | aucun | oui |
| 5 | Invert (`invert.kage`) | non |
| 6 | Invert | oui |
| 7 | Bulle | non |
| 8 | Bulle | oui |
| 9 | Flou | non |
| 10 | Flou | oui |
| 11 | Bulle + Flou + Invert | non |
| 12 | Bulle + Flou + Invert | oui (palier final) |

## Patterns utilisés

### Clean Architecture
- Domain au centre, sans dépendances externes
- UI et Infrastructure dépendent du Domain
- Flux de contrôle: UI → Usecase → Domain

### Command Pattern
Chaque action est une commande avec `CanExecute()` et `Execute()` :
- Facile à tester
- Peut être mise en file d'attente
- Annulation possible (à implémenter)

### ECS (Entity-Component-System)
- **Entity**: Identité + Position
- **Component**: Données (Lifecycle, Matchable...)
- **System**: Logique (LifecycleSystem, CreatureAISystem)

### Observer Pattern
Event Bus pour la communication :
```go
eventBus.Subscribe(CreatureMoved, handler)
eventBus.Publish(NewCreatureMovedEvent(...))
```

Pour les révélations de tuiles, le bus transporte aussi les informations nécessaires au rendu : `grid_id`, `position`, `entity_id` et `flip_direction`.

```go
eventBus.Publish(event.NewEntityRevealedEvent(position, entityID, gridID, flipDirection))
```

**Piège `ProcessQueue`** : `ProcessQueue()` itère sur un snapshot du slice. Les événements publiés via `Publish()` pendant le traitement d'un handler sont perdus. **Tout handler qui publie un événement chaîné doit utiliser `PublishImmediate()`**.

**Nouveau type d'événement** : `CreatureAttacked` — Publié par `RevealAttackSystem` quand le seuil de révélations de la difficulté est atteint à la fin du flip. Payload : `hit_target` (*entity.Position, nil si joueur hors zone). Utilisé par le renderer pour déclencher l'animation de lunge. `AmnesiaStarted` (payload: `turns int`) et `AmnesiaEnded` — gèrent les messages HUD et l'inventaire. `ComboTriggered` — Publié par `ComboSystem` via `PublishImmediate` (sinon perdu dans `ProcessQueue`). Payload : `text`, `count`, `score`, `juiciness`.

## Lancer le jeu

```bash
# Développement
go run ./cmd/game

# Build
go build -o game ./cmd/game
./game

# Tests
go test ./internal/domain/... -v
```

## Contrôles

### Jeu de base (Actions directes)

| Action | Touche / Geste |
|--------|--------|
| Révéler tuile | Relâchement Clic gauche / Doigt (Plateau) |
| Sélectionner tuile révélée | Relâchement Clic gauche / Doigt (Tuile révélée) |
| Désélectionner / Annuler | Échap / Tap hors inventaire (annule le mode suppression) |
| Skip (si 2 tuiles révélées) | Espace ou Bouton SKIP |
| Fin de tour forcée | Espace (sans match en cours) ou Bouton TURN |
| Naviguer entre les zones | Flèches ou ZQSD / WASD / Clic Sortie |
| Rotation plateau (Visuel) | + (Horaire) / - (Anti-horaire) |
| Reset rotation | R |
| Basculer Plein Écran | F11 ou Bouton F/W (Portrait) |
| Aide | H |

### Gestion et Inventaire

| Action | Touche / Geste |
|--------|--------|
| Sélection Butin (Usage) | Relâchement Clic gauche / Tap (Inventaire, hors mode suppression) |
| Utiliser Butin sélectionné | Re-Relâchement / Re-Tap (Inventaire, hors mode suppression) |
| Activer le mode suppression | Clic gauche / Tap sur le bouton **X** (Inventaire) |
| Sélection pour suppression | Tap sur un objet supprimable en mode suppression (bordure rouge) |
| Confirmer la suppression | 2e clic / Tap sur le **X** (supprime uniquement la sélection) |
| Annuler le mode suppression | **X** sans sélection, ou Tap hors inventaire |
| Suppression rapide (tactile) | Appui long (0,5 s) sur un objet en mode suppression (sans infobulle) |
| Infobulle | Appui long (0,5 s) sur un objet en mode utilisation (survol à la souris) |
| Désélectionner Butin | Tap hors inventaire |
| Défilement Inventaire | Molette / Glissement (Drag) vertical |

Le bouton **X** est isolé de la grille d'inventaire qu'il recouvre : aucune sélection d'usage, survol, appui long ou action au relâchement ne peut démarrer dessus. Le clic droit a été retiré.
| Statistiques des zones | I |
| Détails Inventaire | L |
| Atlas des Assets (Toggle) | T |
| Pagination Atlas | Boutons [PRECEDENT] / [SUIVANT] |
| Fermer Atlas | Bouton [X] ou T |

### Paramètres et Debug

| Action | Touche |
|--------|--------|
| Difficulté (E, N, H, I) | F1 à F4 |
| Augmenter Combo (Cheat) | F10 |
| Fenêtre de Debug (Console) | F12 |
| Spawn 1 paire de créatures aléatoire | F9 |
| Spawn 1 paire (console F12) | Bouton `SPAWN PAIR` |
| Spawn toutes les paires de créatures autorisées | Bouton `ALL PAIRS` (console F12) |
| Spawn entités filtrées par paires (+ tuile orpheline) | Bouton `FILTERED` (console F12) |
| Nettoyer plateau (Cheat) | C |
| Révéler tout (Cheat) | F5 |
| Cacher tout (Cheat) | F6 |
| Débloquer Navigation (Cheat) | F7 |
| Réafficher le message de bienvenue | F8 (fenêtre automatique à la première partie, `UserConfig.WelcomeShown`) |
| Changer de grille active | 1 à 9 |
| Retour menu / Abandon | Échap |
| Remplir Inventaire (Debug) | B |

Les spawns (`F9` et boutons `SPAWN PAIR` / `ALL PAIRS` / `FILTERED` de la console F12) passent par `findEmptyPositions(gridID, needed)` (`internal/app/app.go`) : toutes les cases requises sont réservées avant toute création, garantissant des paires sans apparition partielle. `spawnFilteredEntities` ignore les structures/portails (GetMatchID vide → non appairables) et ne spawn que créatures, ressources et pièges par paires, plus la tuile orpheline si le nombre de cases est impair. `sortedEntities` (console F12), `Debug.AllowedCreatures` (`NewWorld` et `ResetDefaults`) ne listent que ces 18 entités apparaissables. Dans la console F12, les boutons de spawn sont sous la liste des filtres et le panneau « MEMORY / LOOT » est décalé à `dw.x + 500`. `S` est réservé à la navigation Sud (`handleNavigationKeys`), y compris console F12 ouverte.

## Ajouter une fonctionnalité

### 1. Nouveau type de ressource

Dans `domain/resource/resource.go` :
```go
case "crystal_shard":
    r.SetLifecycle(component.Lifecycle{...})
    r.SetValue(component.Value{...})
```

Dans `infrastructure/assets/manager.go` :
```go
// Ajouter une icône
crystalImg := ebiten.NewImage(size, size)
// ... dessiner
c.images["resource_crystal_shard"] = crystalImg
```

### 2. Nouvelle action

Dans `usecase/commands.go` :
```go
type HarvestResourceCommand struct {
    World    *domain.World
    Position board.Position
}

func (c *HarvestResourceCommand) Execute() error {
    // Logique de récolte
}
```

Dans `ui/input/handler.go` :
```go
if inpututil.IsKeyJustPressed(ebiten.KeyH) {
    cmd := &usecase.HarvestResourceCommand{...}
    cmd.Execute()
}
```

### 3. Système de Mouvement des Créatures

Le système de mouvement avancé (`CreatureMovementSystem`) permet de définir finement le comportement de déplacement des créatures via des profils configurables.

#### Structure du MovementProfile

```go
// Dans domain/creature/movement.go
type MovementProfile struct {
    Trigger     MovementTrigger    // Quand se déplacer
    Navigation  NavigationLogic    // Où aller
    Mode        MovementMode       // Comment se déplacer
    Frequency   MovementFrequency  // À quelle fréquence
    Orientation Orientation        // Direction du regard
    Collision   CollisionHandler   // Gestion des obstacles
}
```

#### Types de déclencheurs (Trigger)

| Type | Description |
|------|-------------|
| `TriggerPassive` | Aucun mouvement (ressource fixe) |
| `TriggerAuto` | Se déplace à la fin de chaque tour |
| `TriggerOnReveal` | Se déplace dès qu'elle est révélée |
| `TriggerOnEcho` | Se déplace si une autre tuile est révélée |
| `TriggerProximity` | Se déplace si action dans rayon N cases |

#### Bestiaire (Exemples)

| Créature | Déclencheur      | Navigation             | Perception | Mode | AggressionBase (inactive) |
|----------|------------------|------------------------|------------|------|----------------|
| **Lumifly** | Auto             | Attraction (baie)      | Manifest | Over | 0 | Régresse les plantes (décrémente leur stade) |
| **Shadowstalker** | Proximité (4)    | Attraction (Player)    | Cloaked | Swap | 80 | échange de place avec la cible (swap validé) |
| **Echo Hound** | Auto             | Relatif                | Manifest | Swap | 50 | échange de place avec la cible et rebondit 180° quand bloqué |
| **Burrower** | Auto             | Relatif                | Manifest | Under | 20 |
| **Specter** | Echo             | Errance                | Cloaked | Under | 60 |
| **Stonewarden** | OnReveal         | Orientation            | Manifest | Normal | 40 | attaque = rotation grille 90° + shader quake |
| **Moss Monkey** | Proximité (4)    | Attraction (Empty)     | Manifest | Normal | 0 (dynamique) |
| **Flutterwing** | Proximité (2)    | Répulsion (Player)     | Manifest | Over | 0 |
| **Fleeing Sprite** | Proximité (3)    | Répulsion (Player)     | Manifest | Normal | 0 | Fuit le joueur. Attaque : **Vertige** (distorsion + aberration chromatique). Butin : Vision des Intentions. |

#### Types de navigation

| Type | Description |
|------|-------------|
| `NavWander` | Errance directionnelle |
| `NavPatrol` | Suit un itinéraire prédéfini |
| `NavRelative` | Par rapport à son orientation absolue (saute si bloqué) |
| `NavOrientation` | Selon la direction du regard |
| `NavAttraction` | Vise une cible spécifique (Ressource par nom, Joueur, etc.). **Fallback** : errance aléatoire si pas de cible **ou si la position du joueur est indéterminée** (`HasPlayerPosition()` == false). |
| `NavRepulsion` | S'éloigne de la cible. **Fallback** : errance aléatoire si pas de cible **ou si la position du joueur est indéterminée** (`HasPlayerPosition()` == false). |

> **Repli aléatoire des IA de chasse/fuite** : Quand la position du joueur est indéterminée (0 tuile retournée ce tour), les IA `hunting` et `fleeing` des créatures effectuent un déplacement aléatoire (`randomMove`) au lieu d'attirer/répulser vers le joueur. Cela évite tout déplacement factice vers la position (0,0).

#### Ciblage par stade (Lifecycle Filtering)

Les créatures peuvent désormais filtrer leurs cibles selon leur stade de développement via la propriété `ExcludedStages` du `NavigationLogic`. 
Exemple: Les Lumiflies ignorent les Dreamberries au stade 1 et 4.

#### Modes de déplacement

| Mode         | Description |
|--------------|-------------|
| `ModeNormal` | Déplacement standard au sol |
| `ModeSwap`   | Interversion physique de deux tuiles |
| `ModeOver`   | Passe au-dessus des autres tuiles (Tag "flying") |
| `ModeUnder`  | Passe en dessous des autres tuiles (Tag "burrowed") |

#### Validation du Swap (ModeSwap)

Le mode `ModeSwap` est soumis à une **validation bidirectionnelle** avant exécution pour respecter les règles de cohabitation :

1. **Retrait temporaire** : Les deux entités (créature et cible) sont retirées de leur tuile respective.
2. **Vérification créature → tuile cible** : `IsWalkable` vérifie les règles de cohabitation (même espèce interdite, taille/poids, max 3 créatures).
3. **Vérification cible → tuile origine** :
   - Si la cible est une créature : `IsWalkable` vérifie les mêmes règles.
   - Si la cible est une ressource : `HasResourceAt` vérifie qu'aucune ressource n'existe déjà sur la tuile (interdiction de doublon).
   - Si la cible est un piège : pas de restriction.
4. **Échec** : Si une validation échoue, les entités sont restaurées et le mouvement est annulé.
5. **Succès** : Les entités sont placées sur leurs nouvelles tuiles via manipulation directe des slices `EntitiesID`.

#### NOUVEAU : Règles de Perception

Régit comment le monde/joueur perçoit les actions d'une entité via son `PerceptionProfile`.

| Paramètre | Options | Description |
|-----------|---------|-------------|
| **Stealth** | `Manifest`, `Cloaked` | Visibilité de la translation (Bento vs Shadow) |
| **Acoustic** | `Silent`, `Echo` | Émission d'un stimulus sonore lors du mouvement |
| **Traces** | `LeavesTracks` | Si `true`, génère des entités `TypeTrack` |

#### Gestion des collisions

| Type | Description |
|------|-------------|
| `CollideStop` | S'arrête devant l'obstacle |
| `CollideBounce` | Rebondit (change d'orientation 180°) |
| `CollideSlide` | Glisse le long de l'obstacle |
| `CollidePhase` | Traverse certains types de tuiles |

---

### Système d'Attaque par Révélation (RevealAttackSystem)

**Fichier** : `internal/domain/system/reveal_attack_system.go`  
**Tests** : `internal/domain/system/reveal_attack_test.go`

#### Architecture
Dans la variante courante, l'ancien `AggressionSystem` est enregistré dans l'Engine. Le `RevealAttackSystem` reste disponible mais est désactivé/commenté. Dans une variante qui l'utilise, il s'exécute en **Priority 1** (avant le mouvement) et repose uniquement sur la **difficulté** et le **nombre de révélations manuelles de chaque tuile** (par entité). Aucune agressivité de base ni facteur dynamique n'intervient : deux créatures de la même espèce sont indépendantes.

#### Calcul de l'Agressivité
Chaque créature possède un composant `Behavior` avec `RevealCount` (compteur de révélations manuelles de cette entité) et `Aggression` (niveau affiché) :
- `TileRevealed` (`reason: "player_action"`) incrémente `RevealCount` uniquement pour l'entité source.
- `Aggression = min(100, round(RevealCount * 100 / (MaxSafeReveals + 1)))`, avec `MaxSafeReveals` issu de `world.Difficulty` (ou `world.Debug.Difficulty` si `OverrideDifficulty`).
- Seuils : Easy 4 révélations, Normal/Arcade 3, Hard 2, Insane 1.

#### Déclencheur d'Attaque
L'attaque ne se produit **pas** à la révélation, mais à la **fin de l'animation de flip** (`AnimationEnded`, type="flip", state=Revealed). Si `Aggression >= 100` :
1. Vérifie que le joueur a une position déterminée sur le plateau, puis s'il est dans la `ThreatZone` (même logique périphérique qu'avant).
2. Publie `CreatureAttacked` (payload: `hit_target` = position joueur si menacé, nil sinon) → Renderer lance l'animation de lunge et `CreatureAttackEffectSystem` applique les effets par espèce (séisme Stonewarden, troubles cognitifs, shaders) si `hit_target` est présent.
3. Si joueur menacé et pas de *Grâce* : `TakeDamage(10, "physical")` + `PlayerDamaged` event.
4. À la fin du lunge (`AnimationEnded`, type=`"attack"`, `hit_target` présent), `World.initListeners` crée la trace persistante `"intent_beam"` (3 tours) pour prolonger le retour visuel au sol — **uniquement si le joueur a une position déterminée** (`playerPosition != nil`). Si l'attaque ne touche pas le joueur (`hit_target` absent/nil) ou si le joueur est en position indéterminée, aucune trace d'attaque n'est créée.

#### Difficulté
`MaxSafeReveals` dans `DifficultySettings` détermine le seuil de révélations. `AggressionMult` est conservé mais non appliqué.

#### Feedback Visuel
Le `BoardRenderer` affiche une **barre d'agressivité** (orange→rouge) sous les créatures révélées quand `Aggression > 0`, reflétant les révélations effectuées sur cette tuile.

#### Ancien système conservé
`AggressionSystem` (`internal/domain/system/aggression_system.go` et `aggression_test.go`) est intact et enregistré dans les variantes `brave` et sans tag : agressivité modulaire (`AggressionBase` + `AggressionFactors` : `reveals`, `patience`, `inventory`, `species_anger`, `empty_plots`, `toxic_dreamberry`). La base et les facteurs sont accentués par `AggressionMult`. Dans `fair`, c'est `RevealAttackSystem` qui est enregistré.

#### Créer une créature avec un profil de mouvement

```go
// Utilisation des profils prédéfinis
specter, _ := world.SpawnCreature("cave", "specter", pos)

// Création d'un patrouilleur personnalisé
route := []entity.Position{
    {X: 1, Y: 1}, {X: 1, Y: 5}, 
    {X: 5, Y: 5}, {X: 5, Y: 1},
}
warden, _ := factory.CreatePatroller("stonewarden", pos, route)

// Profil personnalisé
profile := &creature.MovementProfile{
    Trigger: creature.MovementTrigger{
        Type: creature.TriggerProximity,
        Radius: 3,
    },
    Navigation: creature.NavigationLogic{
        Type: creature.NavRepulsion,
        Target: creature.TargetPlayer,
    },
    Mode: creature.MovementMode{
        Type: creature.ModeShadow,
    },
    Frequency: creature.MovementFrequency{
        Type: creature.FreqVelocity,
        Velocity: 2,
    },
    Collision: creature.CollisionHandler{
        Type: creature.CollideSlide,
    },
}
```

### Système de Combo (ComboSystem)

**Fichier** : `internal/domain/system/combo_system.go`  
**Tests** : `internal/domain/system/combo_system_test.go`

#### Architecture
Le `ComboSystem` (Priority 10) récompense les associations consécutives. Il s'exécute après tous les autres systèmes pour traiter les événements `TileMatched` et `TileMerged`.

#### Messages et Progression

| Combo Count | Message | XP gagnée |
|-------------|---------|-----------|
| 1 | GOOD! | `base × 1` |
| 2 | NICE! | `base × 2` |
| 3 | GREAT! | `base × 3` |
| 4 | SUPER! | `base × 4` |
| 5 | AWESOME! | `base × 5` |
| 6 | EXCELLENT! | `base × 6` |
| 7 | MARVELOUS! | `base × 7` |
| 8 | INCREDIBLE! | `base × 8` |
| 9 | UNSTOPPABLE! | `base × 9` |
| 10+ | GODLIKE!!! | `base × comboCount` |

- **Base** : `DifficultySettings.PairXP` = `{Easy: 1, Normal/Arcade: 2, Hard/Insane: 3}` ; une paire de pièges (`IsTrapMatchEvent`) maintient le combo sans delta ni XP.
- **Synergie d'association** : Si le match implique plusieurs types d'association (`assoc_types` > 1), le message est `"SYNERGY!"` avec juiciness accrue, **sans bonus XP supplémentaire**.
- **Fusion** : `onMerge` suit `applyComboStep` (même delta d'orientation, même XP `base × comboCount`, même `getJuicyMessage`) ; le niveau de cumul n'intervient pas dans le gain d'XP.

#### Synergie d'orientation (`OrientationSynergy`)

`MatchTilesCommand.Execute` et `MergeTilesCommand.Execute` capturent `entity.CaptureFacing()` (`entity.FacingSnapshot` immuable : `Orientation` + parité effective `Mirrored`) des deux entités **avant** tout `RemoveEntity()` et transportent `"facing"` / `"other_facing"` (`entity.FacingSnapshot`) via `event.AttachFacingPayload`, avec les clés historiques `"orientation"` / `"other_orientation"` (`entity.Direction`) et `"mirrored"` / `"other_mirrored"` (`bool`) conservées pour compatibilité, dans `TileMatched` et `NewTileMergedEvent`. `ComboSystem.applyComboStep` lit les snapshots typés via `payloadFacings` (repli sur les clés historiques pour les événements synthétiques) : aucune règle de parité n'est calculée dans `usecase`. `entity.ClassifyOrientations` (`combo_system.go` délègue) applique la priorité `Opposée` (`a.IsOpposite(b)`, N/S & E/O dans les deux sens) > `Identique` (toutes égales et cardinales `{N,S,E,O}`) > `Perpendiculaire` > `Autre` (diagonale D4 hors `{N,S,E,O}`, payload absent). `ComboDelta` : Easy/Normal/Arcade `+2 / +1 / +1`, Hard/Insane `+2 / -1 / +1` ; `comboCount = max(0, comboCount + delta)` avant `scoreBonus = PairXP * comboCount` et `GainExperience`, juiciness et `getJuicyMessage` calculés sur le **nouveau** `comboCount`. Pour `Identique` / `Opposée`, `comboOrientationLabel(rel, refDir, aFlipped, bFlipped)` (fonction pure) choisit le libellé éphémère : parité identique (`XNOR`) → `MÊME CAP` / `OPPOSÉ` ; parité inversée (`XOR`) avec `refDir = orients[0]` (cap de la première tuile A, axe `N/S` vertical ou `E/O` horizontal) → `REFLET` (Identique·N/S, Opposée·E/O) ou `REFLET OPPOSÉ` (Identique·E/O, Opposée·N/S) ; `Perpendiculaire` / `Autre` → `""`. Le Value Object `entity.Facing` porte l'invariant collant `IsMirrored() == AltSide`, avec `AltSide = AltSide_précédent || flatFlipParity != entity.IsMirrored(Transform)` et activation forcée sur `Revealed → Hidden` avec `plot.Tilt == board.SlopeFlat` : une fois activé, ni `RevealTile` ni une composition D4 (ex. `Rot90 → MirrorD1`) ne l'éteignent. `flatFlipParity` n'est basculée que par `FlipTile` sur la transition `Revealed → Hidden` quand `plot.Tilt == board.SlopeFlat` (`RevealTile` et `Hidden → Revealed` la conservent, tout comme les mouvements de créatures), tandis que les flips directionnels portent la réflexion géométrique dans `Transform` (`entity.IsMirrored(Transformation)`). `Facing.ApplyFlip(flipDir, flatPlot)` est l'unique mutateur du facing ; le composant ECS `component.Facing` (`Type() == "facing"`) porte les données pures `{Transform, FlatFlipParity, AltSide}` (enregistré dans `SpawnResource`/`SpawnResourceLevel`/`SpawnCreature`/`SpawnStructure`/`SpawnTrap`/`AddLootItem`, supprimé dans `RemoveEntity`), tandis que `system.FacingSystem` (`world.Facing()` : `Register`/`Get`/`Set`/`ApplyFlip`) est le seul chemin d'écriture synchronisant composant et façade `BaseEntity.Facing` (`GetFacing()`/`SetFacing()`, `GetTransformation()`/`SetTransformation()`, `IsMirrored()`/`GetOrientation()` déléguant au VO). `FlipTile`, `RevealTile`, `RotateGrid`, `StructureFlipSystem` et `BoardRenderer.UpdateAnimations` passent exclusivement par `FacingSystem`, évitant toute double source de vérité ; la parité reste **hors** `association.Engine.strategies`, sans effet sur `TryAssociate` / `SYNERGIE !` ni sur le delta ou l'XP, et `association.OrientationStrategy` reste exposée uniquement via `Engine.ClassifyOrientation`. `OrientationSynergy` (`PublishImmediate`, `{label, class}`) est émis **avant** toute modification de `comboCount`/`RunExperience` ; le HUD conserve `h.comboMsg` (message juicy + `Count`, persistant tant que le combo est actif, effacé au changement de tour) et `h.orientationMsg` (libellé canonique FR mappé vers `combo.orientation.same/opposite/reflection/reflection_opposite`, timer éphémère `comboZoneOrientationFrames = 60`, effacé uniquement à la fin de son timer). `OrientationSynergy` ne touche pas `h.comboMsg`, et `ComboTriggered` ne touche pas `h.orientationMsg`. `renderJuicyCombo` dessine l'un ou l'autre à la **même hauteur**, sur la baseline historique du combo (`comboZoneLineY() = ComboZoneH/2 + ComboTextOffY`, plus bas dans le cadre) dans `h.comboZoneBuffer` (tampon aux dimensions exactes de `ComboZone`) puis blitte au seul emplacement `(ComboZoneX, ComboZoneY)` : clipping strict, rien hors cadre, pas de `AddMessage`. Le mot juicy et `xN` sont séparés de 14 px (ex. `EXCELLENT!  x6`). `Perpendiculaire` / `Autre` n'émettent aucun événement d'orientation.

Cette règle ne concerne que l'**XP en jeu** : le score de fin (`FinalScore = RunExperience intacte + Σ LootValue`, taxe butin 50 % sur Fuite), l'**XP conservée** (`RetainedRunExperience` : Victoire `×1`, Fuite `floor(×0.5)`, Abandon/Mort `0`), Game Jolt (`Fuite`, `" (triche)"`, ≤ 50 chars) et l'exception obélisque `+500 XP` restent inchangés.

#### Juiciness (1-5)

La juiciness détermine l'intensité visuelle du message :

| Condition | Juiciness |
|-----------|-----------|
| comboCount >= 1 | 1 |
| comboCount > 2 | 2 |
| comboCount > 4 | 3 |
| comboCount > 7 | 4 |
| comboCount > 10 | 5 |

Bonus synergie : +1 (plafonné à 5).

#### Effets Visuels

| Juiciness | Fond | Texte | Animations |
|-----------|------|-------|------------|
| 1 | Bleu-gris | Blanc | — |
| 2 | Olive | Jaune | — |
| 3 | Orange foncé | Or | Tremblement 2px |
| 4 | Rouge | Rouge corail | Tremblement 4px + particules |
| 5 | Violet | Arc-en-ciel | Tremblement 6px + particules + rainbow |

- **Slide-in** : Offset initial 100px, décroissance ×0.85/frame.
- **Outline** : Texte avec contour noir 8-directions (1px).
- **Durée** : Persiste jusqu'à la fin du tour (`TurnCreated`).

#### Conditions de Réinitialisation

- Tour avancé sans match invalide.
- `PlayerDamaged` avec reason `"invalid_match"` ou `"skipped_valid_match"`.

#### Événement ComboTriggered

Publié via `PublishImmediate` (sinon perdu dans `ProcessQueue`) :

```go
ComboTriggered  // payload: text, count, score, juiciness
```

### 4. Nouveau système ECS

Dans `domain/system.go` :
```go
type WeatherSystem struct{}

func (s *WeatherSystem) Priority() int { return 5 }
func (s *WeatherSystem) Update(world *World) {
    // Modifier les ressources selon la météo
}
```

Dans `domain/game.go` (si besoin de ré-exporter).

## Tests

```bash
# Tous les tests
go test ./...

# Seul le domain (rapide)
go test ./internal/domain/... -v

# Avec couverture
go test ./internal/domain/... -cover
```

## Compiler votre projet en WebAssembly

Pour générer le fichier WebAssembly compatible avec Itch.io :

```powershell
# 1. On renomme temporairement le fichier de ressources Windows pour éviter les conflits
Rename-Item ./cmd/game/rsrc.syso rsrc.syso.bak

# 2. On compile pour le WebAssembly
$env:GOOS="js"; $env:GOARCH="wasm"; go build -o hgcv0.2_basic-incursion.wasm ./cmd/game

# 3. On restaure le fichier de ressources
Rename-Item ./cmd/game/rsrc.syso.bak rsrc.syso
```

## Dette technique — validation de performance et reproductibilité

- **Rendu DPR/quakes** : conserver une validation visuelle DPR 1 et DPR 2 avant release sur l'écran titre, la grille 6×6, le HUD/minimap et les effets d'attaque. Vérifier notamment l'absence de bleed autour des rectangles rendus depuis le pixel 1×1 et le cadrage correct du fantôme de quake : snapshot 990×990, playmat 700×700, origine `(290,10)` et padding `145`.
- **RNG local** : les chemins de génération de grille et de peuplement utilisent encore `math/rand` global dans plusieurs packages. Les campagnes reproductibles doivent injecter une instance locale `*rand.Rand` dans ces générateurs/systèmes plutôt que de dépendre d'un seeding global ou d'une mutation de `GODEBUG`.

## Tooltips et mémoire des butins

- **Domaine** (`internal/domain/knowledge/`) : `State` (`Unknown`, `Unclear`, `Partial`, `Known`, `Mastered`, `Forgotten`), `Memory`, `Entry{Level, ClearUsesCount, AnchorCount, Degradation, LastAmnesiaTurn}`. Les usages valides incrémentent `ClearUsesCount` et l'ancrage ; le seuil de maîtrise est table-driven et croît avec le niveau. `EffectiveResistance = clamp(baseResistance + anchorBonus - levelPenalty, 0.05, 0.95)`, avec `RollFunc` injectable pour des tests déterministes. Aucun état n'est modifié par le rendu.
- **Temporaire vs persistant** : `OnAmnesiaStart(turn)` snapshotte les états et incrémente `Degradation` ; `OnAmnesiaEnd(turn, severity)` tente la résistance puis dégrade. `Mastered`, `Forgotten`, `AnchorCount` et `LastAmnesiaTurn` survivent aux tours et à la réinstanciation de `World` via `SaveData.Knowledge`.
- **Anti-triche** : le provider (`internal/ui/tooltip/`) refuse tout butin absent de l'inventaire et filtre `DiscoveryStates == StateHidden` avant de lire la minicarte. Aucune tuile cachée du plateau n'est transmise.
- **Amnésie (affichage)** : quand `World.Player.AmnesiaTurns > 0`, `Provider.loot()` retourne « Butin inconnu » (`tooltip.loot.unknown`) comme titre et le message d'oubli `tooltip.memory.forgotten` comme unique ligne, pour tout objet de l'inventaire (portail portable inclus) ; `State`, `Resistance` et `Mastered` sont réinitialisés. Le contrôle anti-triche reste appliqué avant ce masquage, et les états persistés de `knowledge` ne sont pas modifiés.
- **I18N & rendu** : toutes les chaînes passent par `i18n.T` (clés `tooltip.*` en FR/EN, test de parité), `textutil.WrapText` et `utf8.RuneCountInString`. Le renderer applique un délai de 0,3 s au survol souris (`HasMouseHover()` en jeu, `HasMouseHoverAllowStatic()` dans le menu), un clamping dynamique à l'écran (fallback 1280×720), un appui long tactile (`OnLongPressTooltip` → `ToggleAt`, seule source d'infobulle en tactile, fermée ~0,5 s après relâchement via `OnLongPressTooltipEnd` → `ScheduleClear(30)` traité dans `Draw`) et un cooldown anti-spam. `Application.Update()` appelle `TrackPointerFrame()` dès la première frame et `updateMenu()` appelle `Input.UpdatePointer()`, garantissant les infobulles de difficulté au premier lancement sans `config.json` ; `TitleScreen.ButtonAt()` renvoie `""` tant que les boutons titre ne sont pas à 100 % de révélation/activité. Le décalage d'ascence est appliqué au premier texte pour éviter qu'il ne colle au bord supérieur. Aphasia, Agnosia, Amnesia, Vertige et Invert n'altèrent que l'affichage.
- Les infobulles des boutons contextuels disposent d'un solveur de placement adapté aux zones HUD ; les jauges, la minicarte et les butins conservent leur placement historique proche du curseur.
- **Écran titre** : les boutons `Aventure/Continuer`, `Profil`, `Arcade`, `Tutoriel` et le drapeau de langue disposent de leur propre infobulle via `TitleScreen.ButtonAt`. Les modales (difficulté, profils) inhibent les infobulles de l'écran derrière elles.
- **Boutons contextuels** : `HitTestIncludingInactive` permet d'afficher l'infobulle même d'un bouton désactivé ; le provider suit le libellé courant (`Cacher`/`Hide`, `EXTRACT`, `STAY`, `CAST`, `ABORT`, `END GAME`, `RETIRER`/`TAKE OFF`) plutôt que le seul identifiant du bouton. Quand exactement une tuile révélée est un piège, `ButtonState.EffectiveID` passe `BtnMatch` et `BtnMerge` en `BtnTakeOff` (coût 3 mana + 1 sanité, infobulle `tooltip.action.take_off.role`) tout en conservant leur `ID` physique pour les animations et l'indexation de `states`. `HitTest` / `HitTestIncludingInactive` renvoient l'ID physique ; `EffectiveButtonID()` résout l'action effective avant le coût, le handler et l'infobulle. `EstimateActionCost` reçoit `DifficultySettings.PairManaCost` pour MATCH ; l'infobulle du choix de difficulté affiche `tooltip.difficulty.mana_cost` à la place de l'ancienne ligne d'agressivité (`AggressionMult` reste un paramètre interne).
- **Contenu conditionnel** : `Content.Lines` contient des `Line{Text, Visible}`. Le renderer ignore les lignes dont le drapeau est faux (coût absent, sorties inconnues, panique inactive...), ce qui évite d'afficher des informations sur des éléments non présents. Les raccourcis clavier ne sont pas affichés dans les infobulles. Le padding haut et bas est symétrique (ascendance + descente prises en compte). `Provider.action()` n'ajoute jamais de ligne de risque pour `turn` (END TURN) : avec 0 ou 1 tuile révélée il n'y a aucune pénalité, et avec 2 tuiles le bouton est inactif au profit de MATCH/MERGE/SKIP (cohérent avec `updateButtonHover()`).
- **Badge d'état** : les boutons contextuels affichent `ACTIF`/`INACTIF` (FR) ou `ACTIVE`/`INACTIVE` (EN) en badge dans le coin supérieur droit, plutôt qu'une ligne « Available/Not available ». La largeur du panneau réserve la place du badge pour éviter tout chevauchement avec le titre.
- **Connaissance initiale** : `NewWorld()` force `portable_portal` en `Mastered` — c'est le dernier recours du joueur pour quitter les éclats de plan. Ce marquage est réappliqué au chargement d'un slot. `MarkUsed()` enregistre son premier déploiement : avant, l'infobulle dit « A utiliser en cas d'urgence », après « Me permet de quitter les éclats de plan ».
- **Butins** : l'infobulle n'affiche que le nom et ce que le personnage sait ; niveau, résistance et palier de maîtrise restent silencieux pour le joueur (ils demeurent dans le domaine pour la logique et le debug).
- **Boutons contextuels** : la première ligne affiche le **nom du bouton** avec le badge d'état aligné à droite ; viennent ensuite le rôle court puis les coûts/risques, **uniquement quand le bouton est actif**. Les libellés « Available / Not available » et les conditions d'activation ont été retirés : la couleur suffit, le détail explicite ira dans la section How to Play. Textes FR/EN : MATCH « Lier deux tuiles liées pour un butin / Pénalité si invalide », MERGE « Fusionner en tuile de rang supérieur / Pénalité si invalide », SKIP « Passer sans lier les tuiles / Pénalité si un lien était possible ». MATCH coûte `PairManaCost` (`Easy 3, Normal/Arcade 2, Hard/Insane 1`) mana et 1 sanité ; MERGE coûte `3 * (niveau cumulé + 1)` mana et 1 sanité ; SKIP coûte 1 sanité ; END TURN affiche `Wait / Cost: 1 sanity` (FR : `Attendre / Coût : 1 sanité`) sans signe négatif.
- **Debug F12** : section `MEMORY / LOOT` pour forcer les six états sur le butin survolé et simuler un jet d'altération.

