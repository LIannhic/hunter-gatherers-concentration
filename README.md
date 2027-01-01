# Hunter Gatherers Concentration

> Ce puzzle-aventure réinvente le "Memory" en outil de survie stratégique. Associez des tuiles pour capturer des entités, récolter des ressources et créer des artefacts. Un défi cognitif au tour par tour où chaque erreur de mémoire fragilise votre progression.

---

## Concept

Le projet propose une expérience de puzzle-aventure en tour par tour, où la mécanique du "Memory" est réinventée pour devenir un outil d'exploration et de survie. Dans ce jeu, l'association de paires identiques permet d'interagir avec un environnement complexe. Le joueur doit faire preuve de mémoire pour capturer des entités, récolter des composants et manufacturer des artefacts. En transformant un exercice cognitif en une boucle de gameplay profonde, le jeu invite à une réflexion calme mais tendue, où chaque erreur peut altérer la stabilité de l'expérience.

## Contexte

L’univers du jeu prend racine dans un monde marqué par la coexistence de la réalité matérielle et de plans de réalités alternatifs, des dimensions oniriques et ésotériques où les souvenirs et les symboles acquièrent une substance physique. Dans ces contrées instables, les ressources ne sont pas inertes : elles naissent, mûrissent et réagissent selon des cycles mystérieux que seuls les initiés savent décrypter. Le récit suit le parcours d'un jeune protagoniste soudainement propulsé au rang de "récolteur" suite à une rupture brutale de son apprentissage. Sans avoir achevé sa formation, il hérite de la lourde responsabilité de subvenir aux besoins d'un foyer fragilisé par l'absence et les dettes.
L’enjeu narratif réside dans la tension entre la grisaille du monde réel et l'étrangeté fascinante des plans parcourus. Chaque incursion est une nécessité vitale : le héros doit apprendre à déchiffrer les indices d'un environnement qui cherche autant à se dissimuler qu'à l'entraver. La survie ne dépend pas seulement de sa force, mais de sa capacité à comprendre la faune éthérée qui marque son territoire et transforme le décor. Le contexte impose ainsi un poids émotionnel à chaque tour de jeu : le joueur n'explore pas par simple curiosité, mais pour allouer les gains de ses découvertes à une famille dont l'avenir dépend de sa maîtrise croissante des lois invisibles de ces dimensions.

## Fonctionnalités principales et Contenus

Le projet se définit par un système de jeu hybride alliant le puzzle mental, la survie et la gestion. Le contenu principal repose sur une mécanique d'association de paires identiques : le joueur mémorise des visuels pour récolter des ressources ou capturer des entités. Ce système est soutenu par un écosystème dynamique où les ressources ne sont pas de simples objets inertes, mais des entités vivantes capables de maturer, de se propager ou de réagir aux interactions environnementales. Le plateau de jeu devient ainsi un monde en constante mutation, influencé par des structures interactives telles que des terriers ou des zones de dissimulation qui modifient la visibilité et la sécurité du plan.
L'expérience propose une profondeur stratégique s'appuyant sur une double boucle de progression. En mission, le joueur doit composer avec des créatures aux comportements riches, capables de transformer le terrain ou de laisser des traces persistantes de leur passage, offrant un défi de lecture environnementale permanent. Hors mission, le contenu se déplace vers une gestion de méta-progression exigeante : le foyer familial devient un enjeu central où chaque ressource collectée doit être judicieusement allouée pour assurer la survie du groupe et l'évolution des capacités du protagoniste. Cette richesse de contenu vise à récompenser l'expertise du joueur, transformant chaque incursion en une opportunité de déchiffrer les secrets d'un univers où l'indice visuel et le cycle de vie des éléments sont aussi cruciaux que la mémoire pure.

## Mécanisme

Le gameplay repose sur une gestion rigoureuse des ressources et du temps, dictée par un système en tour par tour. Chaque interaction, qu’il s’agisse de retourner une tuile ou d’utiliser un objet, consomme une unité de ressource (temps ou mana), forçant le joueur à planifier ses mouvements au sein d’une limite de tours impartis. La survie dépend de la gestion d'une barre de santé, physique ou mentale, qui s’érode au fil des erreurs ou des confrontations.
L’aspect central de l’association de paires identiques enrichit la mécanique de mémoire classique. La difficulté est modulable via des variables structurelles, comme l'éparpillement des paires ou la visibilité de l'inventaire. Le choix de la difficulté s'effectue avant le lancement d'une expédition, soit lors de la création d'un nouveau profil, soit via un bouton dédié sur la carte de profil existante.

Enfin, l'environnement est rendu vivant et menaçant par la présence de créatures aux comportements déterminés : celles-ci occupent des placements précis et effectuent des déplacements prévisibles mais contraignants, obligeant le joueur à adapter sa stratégie de mémorisation en fonction de leurs mouvements sur le plateau.

### Équilibre de la Population

Chaque zone (grille) est remplie selon un pool commun de créatures, ressources et pièges :
- **Pool commun** : 6 espèces de créatures (5 globales + 1 exclusive au biome), 5 types de ressources (4 globaux + 1 exclusif au biome), et des pièges — soit 12 variétés au total.
- **Priorité aux exclusives** : Les entités exclusives du biome sont placées en premier.
- **Tirage aléatoire** : Toutes les variétés (dont pièges) sont tirées au hasard dans le pool commun.
- **Max 4 tuiles par variété** : Chaque espèce ou type de ressource ne peut apparaître que 2 paires (4 tuiles) maximum dans une zone.
- **Pièges dans le pool** : Les pièges font partie du pool global et sont tirés aléatoirement comme n'importe quelle autre entité (plus de paires fixes).
- **Tuile orpheline** : Si le nombre de cases est impair, la dernière tuile est **systématiquement un piège** (retiré par `DiscardTrapCommand` pour **3 mana et 1 sanité**, via le bouton contextuel **RETIRER / TAKE OFF** ou un second clic sur le piège révélé).

Cette répartition garantit une diversité maximale tout en laissant la part belle au hasard.

### Génération du Monde (Plan Onirique)

Le monde est généré au démarrage de chaque partie (pas au lancement de l'application) via `LayoutGenerator` :

- **Moment de génération** : `StartGameWithSlot()` et `StartArcadeGame()` appellent respectivement `World.GenerateLayout()` et `World.GenerateArcadeLayout()`.
- **Zone de départ et d'arrivée** : Toujours 6×6 pour accueillir les portails, quel que soit le niveau.
- **Progression du départ vers l'arrivée** : Sur le chemin principal, la taille des grilles augmente avec la position dans le parcours.
- **Aucune impasse** sur la zone de fin.
- **Taille des impasses** : les impasses suivent la même progression croissante vers la zone de fin que le chemin principal. Une impasse accessible depuis la zone de commencement a toujours la **taille minimale** de la difficulté ; sinon elle reprend la taille de sa zone parente (`addDeadEnds`).
- **Garde-fou d'extension** : l'extension du chemin principal est strictement bornée par `min(niveau du joueur, victoires Aventure)` (clampée à `0` si négatif), avec un plafond de 40 zones pour tenir compte de la taille variable des grilles (`3×3` à `6×6`), des 1 à 2 impasses et de la saturation de la minimap `9×9`. L'instantané de début de run (`captureRunStart`) est pris avant la génération pour éviter qu'un niveau résiduel ne fausse ce minimum.

#### Tailles de grilles par difficulté

| Difficulté | Tailles possibles (largeur × hauteur) |
|------------|---------------------------------------|
| Easy | 3×3, 3×4, 4×3, 4×4 |
| Normal | 3×4, 4×3, 4×4, 4×5, 5×4 |
| Hard | 4×5, 5×4, 5×5, 5×6, 6×5, 6×6 |
| Insane | 6×6 uniquement |

### Séquence des structures (Dolmen / Obélisque)

Dans la zone de départ (dolmens) et la zone de fin (obélisques), une mécanique de séquence de basculement est disponible :

**Zone de départ** — Une seule fois par partie, si le joueur passe un tour dans la zone de commencement, les 4 tuiles dolmen basculent l'une après l'autre (face révélée → face cachée) dans un ordre aléatoire et avec un sens de bascule aléatoire. Le basculement neutre (SlopeFlat) est exclu. Après la séquence, les dolmens sont bloqués pour le reste de la partie. Cette séquence est mémorisée.

**Zone de fin** — Les 4 tuiles obélisque sont générées face révélées. Le joueur les fait basculer face cachée une par une. Quand les 4 sont basculés, les boutons contextuels du Playmat deviennent :
- MATCH / MERGE → **CAST** (valider la séquence)
- SKIP / TURN → **ABORT** (annuler)

Si le joueur réussit à reproduire la séquence des dolmens à l'identique (même ordre des positions, mêmes sens de bascule), il remporte **500 XP** et les obélisques sont bloqués. **Exception explicite** à la règle « seuls les appairages et les fusions rapportent de l'XP » : cette récompense d'énigme reste créditée via `Player.GainExperience` (elle compte dans `RunExperience`, donc dans le score de fin, et dans l'XP conservée selon l'issue). En cas d'échec, un coût en mana croissant (20 + 10 par tentative) est appliqué et les obélisques sont ré-révélés face visible pour une nouvelle tentative.

Les structures dolmen et obélisque ne sont jamais affectées par la fermeture automatique des tuiles en fin de tour.


### Modes de jeu à l'écran titre

L'écran titre propose trois modes de jeu principaux :
- **ADVENTURE (Aventure)** : L'expédition normale à travers le réseau de zones du plan onirique avec gestion de l'inventaire, des portails et de la méta-progression.
- **ARCADE** : Une incursion rapide et condensée sur une grille unique 6x6 sans navigation inter-zones.
- **TUTORIEL** : Un entraînement sur tuile unique pour maîtriser le retournement, l'orientation et les situations de crise (voir ci-dessous).

#### Tuile Interactive de l'Écran Titre
L'écran titre intègre au centre une tuile de démonstration interactive :
- **Bascule 3D Indéfinie** : Le joueur peut cliquer sur la tuile pour la faire tourner indéfiniment (Face cachée ↔ Face révélée) avec la même animation et physique 3D que sur le plateau de jeu.
- **Survol Réactif 3D** : Le survol de la tuile réagit en temps réel à la position de la souris avec l'effet de levier 3D, l'extrusion de tranche et les tranches lumineuses (`drawSlices`) identiques aux tuiles en jeu.
- **Renouvellement Aléatoire** : À chaque réaffichage de l'écran titre, une entité différente est piochée aléatoirement dans le pool complet des 19 entités du jeu (créatures, ressources, pièges, portail).
- **Illusion de Transparence (Dos Miroir)** : La face arrière affiche l'icône de l'entité inversée horizontalement (`Scale X = -1`), créant une illusion parfaite de transparence à travers une dalle en cristal/verre.
- **Déverrouillage Progressif des Boutons** : Au tout premier lancement, les boutons du menu principal sont totalement **invisibles** (0% d'opacité) et **non-cliquables**. Manipuler la tuile 4 fois (4 flips complets) révèle progressivement les boutons (+25% d'opacité par flip). Au terme du 4e flip, les boutons deviennent pleinement cliquables et cet état est conservé définitivement dans la configuration générale (`config.json` / LocalStorage).

#### Disposition des boutons
La pile centrale de l'écran titre (`ADVENTURE/Continuer`, `PROFIL`, `ARCADE`, `TUTORIEL`) est décalée vers le bas : `X = 540..740` (200 × 50 px), avec `Y = 320`, `380`, `440` et `500`. Le libellé « Changer de profil » accompagne le bouton `PROFIL` à `Y = 425` ; le sélecteur de langue reste excentré en bas à droite (`X = 1100, Y = 620`).

Le bouton **Retour** du menu **PROFIL** (`profile.back`) occupe exactement la même zone en haut à gauche que le bouton **BACK** du **TUTORIEL** (`tutorial.back`) : `X = 30, Y = 30, 120 × 56 px`. Les zones de clic et de survol (`TitleScreen.ButtonAt`, `SaveMenu.HandleClick`, `TutorialScreen.HandleClick`) suivent ces coordonnées.

### Mode Tutoriel

Le bouton **TUTORIEL** ouvre un entraînement dédié sur une tuile centrale unique. Une consigne aléatoire demande d'obtenir une orientation donnée (« Regarder en haut/bas/à gauche/à droite »). Le joueur clique sur la tuile, dans le secteur correspondant au sens de bascule souhaité ; les huit flèches autour de la tuile indiquent le résultat attendu pour chaque côté et restent informatives (le clic se fait toujours sur la tuile, comme sur le plateau de jeu).

La progression compte **3 réussites consécutives par niveau**. Atteindre le seuil **débloque le niveau suivant** pour la sélection directe (boutons latéraux) **sans interrompre les exercices** : la consigne change et l'entraînement continue, comme au niveau 4. Le niveau maximal débloqué est sauvegardé dans `UserConfig.TutorialMaxLevel` et restauré au lancement. À partir du **niveau 3**, la couronne d'indications est **masquée au lancement** du niveau et n'apparaît qu'**après une erreur** (y compris sur les niveaux avec attaque) ; elle se masque de nouveau à la réussite suivante.

| Niveau | Mécanique |
|--------|-----------|
| 1 | Tuile sans dos distinct, indications visibles |
| 2 | Dos distinct introduit (la tuile se cache avant chaque essai) |
| 3 | Couronne masquée au départ, réaffichée en cas d'erreur |
| 4 | Attaque directionnelle : réussir sans être touché (`Succès + Missed!`) |
| 5 | Effet **Inversion** seul |
| 6 | Effet **Inversion** + attaque directionnelle |
| 7 | Effet **Bulle** seul |
| 8 | Effet **Bulle** + attaque directionnelle |
| 9 | Effet **Flou** seul |
| 10 | Effet **Flou** + attaque directionnelle |
| 11 | Tous les effets (**Bulle + Flou + Inversion**) |
| 12 | Tous les effets + attaque directionnelle (palier final) |

Les niveaux d'attaque (4, 6, 8, 10, 12) affichent la zone de menace du Lumifly (rayons blancs), la zone d'impact rouge si le joueur est touché et l'animation de lunge. Les rayons blancs sont placés à mi-distance entre la tuile et la case menacée virtuelle, avec le même espacement qu'une grille 4×4 du plateau principal. Quand l'attaque touche, le rayon blanc de la direction touchée est remplacé par l'impact rouge au bord de la tuile (2 rayons blancs + 1 rouge) ; une attaque manquée conserve les 3 rayons blancs. L'ancre du joueur est déterminée par le bord de la tuile cliqué, exactement comme dans le jeu principal. Les effets négatifs utilisent les mêmes shaders que les attaques de créatures (Inversion, Bulle, Flou).

### Mode Arcade

Le mode **Arcade** est un mode d'incursion rapide qui utilise une grille unique de type **BiomeDefault** (6x6) sans zone de départ/arrivée ni portail portable. Il permet d'expérimenter les mécaniques du jeu dans une session intense.

#### Fonctionnalités
- **Pool étendu** : Toutes les créatures et ressources exclusives de tous les biomes (Forest, Cave, Swamp, Desert) sont incluses, soit **17 types** au total (9 créatures + 8 ressources ; **pièges exclus** car le bouton RETIRER / TAKE OFF ne s'applique qu'à l'Aventure).
- **Difficulté isolée** : la difficulté Arcade est figée (`LevelArcade`) ; F1–F4 et la section difficulté de la console F12 sont sans effet, et une session Arcade n'écrit jamais dans la difficulté ni les statistiques du profil Aventure (retour au menu en Aventure).
- **Sécurité de faisabilité des paires** : Le mode commence avec **1 paire** initiale. Ensuite, **aucune tuile n'apparaît tant qu'une paire légale (match ou fusion) existe** (pièges exclus) ; dès qu'il n'y en a plus, un lot de `SpawnLevel` paires aléatoires distinctes est généré, **sans favoriser le type d'un survivant cumulé**. Les matchs **et** les fusions comptent comme des paires dans `MatchesSinceLastLevel` et font monter `SpawnLevel` ; la progression des fusions est traitée avant le contrôle de faisabilité. Une paire de pièges (cas résiduel) ne compte pas dans la progression.
- **Détection d'impossibilité** : `HasValidPair` vérifie deux entités de même type **et même niveau de cumul**. Si aucune paire n'est possible après le spawn de sécurité (grille pleine), ou si la **jauge de mana tombe à zéro** (plus aucune paire réalisable), le jeu se termine immédiatement (Game Over). Aucun log ni plateau `[NAVIGATION]` en Arcade.
- **Prévisualisation des nouvelles tuiles** : À chaque ajout de paires (paire initiale, spawn après match/merge, refill automatique), les tuiles sont révélées puis masquées après la durée effective de prévisualisation (3 s en Arcade pour `fair`, 0,8 s pour `brave`), avec les boutons **Cacher** / **Hide** et une jauge cyan→ambre. Les ressources issues de la propagation d'une tuile existante ne déclenchent pas cette prévisualisation. Un End Turn / Skip clôt immédiatement l'aperçu. L'apparition étant aléatoire, la position du joueur est neutralisée pendant le spawn : les créatures peuvent devenir excédées (le message reste affiché) mais aucune confrontation ne peut le frapper à ce moment.
- **Score** : L'affichage du score est présent même en cas de défaite (Game Over).
- **REJOUER** : Le bouton REJOUER redémarre directement en mode Arcade.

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
| Portail Portable | Structure | Global (exclu en Arcade) |

### Système d'Attaque par Révélation (par tuile)

Chaque créature possède une **Agressivité** calculée uniquement à partir du **nombre de révélations manuelles de cette tuile** et de la **difficulté** (`RevealAttackSystem`). Il n'y a **ni agressivité de base par espèce** ni facteurs dynamiques : toutes les espèces partagent la même règle, et deux créatures de la même espèce évoluent indépendamment (retourner l'une ne fait pas monter l'agressivité de l'autre).

#### Calcul de l'Agressivité
- Seules les révélations explicites du joueur (`TileRevealed`, `reason: "player_action"`) incrémentent `Behavior.RevealCount` de l'entité concernée.
- Chaque révélation ajoute `100 / (MaxSafeReveals + 1)` % d'agressivité, plafonnée à 100 :

| Difficulté | MaxSafeReveals | Par révélation | Attaque à la |
|------------|----------------|----------------|--------------|
| Easy | 3 | 25 % | 4e révélation |
| Normal / Arcade | 2 | ~33 % | 3e révélation |
| Hard | 1 | 50 % | 2e révélation |
| Insane | 0 | 100 % | 1re révélation |

- Le compteur suit l'entité tant qu'elle existe (y compris si elle change de case), et reste cumulatif au fil des révélations.

#### Seuil d'Attaque et Effets Logiques
Lorsqu'une créature est révélée (fin d'animation de flip `AnimationEnded`, état `Revealed`), si son **Agressivité ≥ 100**, elle déclenche une **Attaque Immédiate** (Lunge) :
- Vérifie si le joueur est dans sa **Zone de Menace** (même logique que l'ancienne Confrontation).
- **Condition de Succès** : Les dégâts et effets ne s'appliquent que si l'attaque **touche** le joueur. Si l'attaque ne touche pas, le joueur n'a rien.
- Inflige **10 dégâts physiques** (sauf si *Grâce* active).
- **Effets Spécifiques au Monde** : Centralisés par le `CreatureAttackEffectSystem`.
- **Stonewarden** : Son attaque provoque un séisme de rotation (pivote la grille de 90°).
   - **Echo Hound** : Déclenche l'état **Aphasia** (3 tours).
   - **Burrower** : Déclenche l'état **Ataxia** (3 tours).
   - **Moss Monkey** : Déclenche l'état **Agnosia** et l'effet visuel de **Mousse Coulante** (3 tours).
   - **Specter** : Déclenche l'état **Amnesia** (5 tours).
   - **Flutterwing** : Déclenche l'effet visuel d'**Inversion de couleurs** (2 tours).
- Déclenche des effets visuels selon l'espèce (Blur pour Shadowstalker, Bulle pour Lumifly, Vertige pour Fleeing Sprite, Inversion pour Flutterwing).
- Publie l'événement `CreatureAttacked` pour l'animation et `PlayerDamaged` pour le HUD.

#### Feedback Visuel
Sur les tuiles révélées, une **barre d'agressivité** (orange → rouge) s'affiche en bas de la créature, permettant d'anticiper le danger à partir des révélations déjà effectuées. Les **informations graphiques de la tuile** — point de comportement, jauge d'agressivité et lettre de stade — sont dessinées en dernier calque, au-dessus du liseré de fusion, pour rester entièrement visibles à tous les niveaux : le **point** coloré près du centre d'une créature indique son état d'IA (`hunting` rouge, `fleeing` bleu, `pollinating` vert, gris sinon), la **lettre de stade** des ressources est la première lettre du stade de maturation centrée dans un cercle noir posé sur la bordure en bas à droite de la tuile, et le **fond** `Bg` est la couleur propre à l'espèce/ressource qui remplit l'intérieur du liseré (carré 75 % au niveau 0).

> **Note** : il existe deux variantes de build. `fair` utilise `RevealAttackSystem` ; l'agressivité est indépendante pour chaque tuile/créature et le nombre de révélations sans risque vient de la difficulté. `brave` utilise l'ancien `AggressionSystem` modulaire ; tous les facteurs sont accentués par le multiplicateur de difficulté. Sans tag de build, la variante par défaut est `brave`.

La prévisualisation dépend de la variante. Dans `fair`, elle conserve les durées configurées par difficulté. Dans `brave` (et dans le build sans tag), elle vaut 1,3 s en Easy, 0,8 s en Normal, 0,3 s en Hard et 0,1 s en Insane.

Pour produire les deux variantes sous Windows :

```powershell
.\build-fair.ps1
.\build-brave.ps1
```

Les deux scripts peuvent aussi être remplacés directement par `go build -tags fair -o hunter-gatherers-fair.exe ./cmd/game` et `go build -tags brave -o hunter-gatherers-brave.exe ./cmd/game`. Les tags `fair` et `brave` ne doivent pas être combinés.

---

### Minimap et Exploration (Fog of War)

Le plan onirique est un réseau de zones interconnectées. Pour s'orienter sans briser le mystère, la minimap utilise un système de **brouillard de guerre dynamique** :

- **Rendu Centré** : La zone actuelle est toujours fixée au centre de la minimap (grille 9x9). Le reste du monde glisse autour lors des transitions.
- **Persistance de l'Entrée** : En entrant dans une nouvelle zone, la sortie par laquelle le joueur arrive est **automatiquement révélée et appairée**, symbolisant le chemin connu.
- **États de Découverte** :
  - **Inconnu** : Zone cachée.
  - **Adjacent** : Silhouette grise (route possible identifiée). Les sorties découvertes restent affichées en permanence.
  - **Visité** : Affiche l'icône du biome (Forest, Cave, Swamp, etc.).
  - **Actuel** : Indicateur doré pulsant.

### Matrice de Dégâts (MATCH vs SKIP)

Le jeu punit l'inattention et la précipitation via une matrice de décision stricte lors de l'interaction avec des paires de créatures ou de ressources :

| État de la paire | Action: **MATCH** | Action: **SKIP** |
| :--- | :--- | :--- |
| **VALIDE** | 0 Dégât (Succès) | Pénalité (Erreur) |
| **INVALIDE** | Pénalité (Échec) | 0 Dégât (Prudence) |

- **Dégâts (Créatures)** : `nombre de créatures révélées * 10` points de vie.
- **Mana (Ressources)** : `nombre de ressources révélées * 5` points de mana.
- **Toxicité** : Les ressources peuvent infliger des dégâts de **Poison** constants et dégressifs au joueur si elles sont révélées à certains stades (ex: Dreamberry au stade 4).
- **Match Valide** : Les entités sont capturées/récoltées (Loot).
- **Match Invalide** : Les tuiles se referment violemment.
- **Skip** : Permet de refermer les tuiles sagement si aucune paire n'est identifiée.

### Confrontation et Animations d'Attaque

Chaque créature possède une **Zone de Menace** (directions qu'elle attaque).
- **Placement Périphérique** : Le joueur agit depuis le bord des cases du plateau de jeu. Sa position (`entity.Position`) et son ancrage (`BorderPosition`) sont déterminés par l'endroit où il clique pour révéler une tuile. À l'arrivée dans une zone, le joueur est placé sur le bord du plateau de jeu côté navigation, avec une empreinte de pas indicative.
- **Animation de Lunge** : Lors du dévoilement (Hidden -> Revealed), la créature effectue une translation brusque de quelques pixels vers sa zone de menace, suivie d'un retour lent à sa position initiale.
- **Indicateurs de Menace** : Durant cette animation, des demi-cercles blancs (Intention de Menace) apparaissent entre la créature et les cases qu'elle menace. Ces indicateurs s'affichent même si la cible est en dehors de la grille (sur le tapis de jeu).

#### Attaque par Agressivité (Remplace l'ancienne Confrontation)
L'attaque ne se déclenche plus systématiquement à la révélation. Elle est désormais conditionnée par le **Système d'Attaque par Révélation** :
1. Le joueur révèle une créature (`reason: "player_action"`).
2. Le **RevealAttackSystem** incrémente le compteur de révélations de cette tuile et recalcule son agressivité selon la difficulté (sans agressivité de base ni facteurs).
3. À la fin de l'animation de flip (`AnimationEnded`), si **Agressivité ≥ 100** :
   - Vérification de la **Zone de Menace** (même logique qu'avant).
   - Si le joueur est menacé : **10 dégâts physiques** (sauf *Grâce* active).
   - Effets visuels spécifiques à l'espèce (Blur Shadowstalker, Bulle Lumifly).
   - Événement `CreatureAttacked` publié pour l'animation.
- **Visualisation des Dégâts** : Une attaque réussie remplace l'indicateur blanc par une marque rouge intense synchronisée avec le mouvement brusque, puis laisse une trace d'impact persistante au sol pendant 3 tours.
- **Esquive** : En choisissant de "tirer" la tuile depuis un angle mort de la créature, le joueur peut éviter l'attaque lors de la révélation.

### Compte à rebours temps réel (Turn Timer)

Pour rompre le rythme classique du Memory et simuler l'urgence de la survie en plan onirique, chaque tour est soumis à une **pression temporelle dynamique** :

- **Durée** : dépend de la difficulté (15s en Easy, 10s en Normal, 5s en Hard, 5s en Insane).
- **Prévisualisation** : à la première entrée dans une grille, les tuiles éligibles sont révélées puis masquées automatiquement. Le `TurnTimer` est suspendu pendant cette phase (il reprend ensuite sans perte).

| Difficulté | Prévisualisation | Ratio de tuiles révélées |
|------------|------------------|--------------------------|
| Easy | 5 s | 100 % |
| Normal | 3 s | 100 % |
| Hard | 1 s | 100 % |
| Insane | 1 s | 50 % (sélection déterministe par grille) |

- **Arrêt anticipé** : pendant la prévisualisation, les quatre boutons du Playmat affichent **Cacher** / **Hide** (touche **Espace** également). Un clic masque immédiatement les tuiles et rend le contrôle au tour, sans consommer celui-ci.
- **Reset** : le timer se réinitialise à chaque action volontaire (retourner une tuile, Match, Skip, Fin de tour).
- **Auto-skip** : si le timer atteint 0, le système simule automatiquement un **Skip** via l'événement `turn_timer_expired`. Avec deux tuiles révélées, l'action utilise la même logique pénalisante qu'un Skip utilisateur ; avec moins de deux tuiles révélées, elle conserve le comportement End Turn/Skip prévu.
- **Feedback visuel** :
  - Le bouton **Skip** se remplit progressivement d'une couleur violette, puis passe au rouge brique en phase d'alerte.
  - Pendant la prévisualisation, tous les boutons se remplissent en **bleu-sarcelle** (`#2EC4B6`), puis en **ambre** (`#F59E0B`) dans les 25 % finales avant masquage — palette distincte de celle du `Turn Timer`.
  - La jauge de **Santé Mentale** tremble de plus en plus fort lorsque le timer descend sous les 3 secondes (phase de panique).

### Paramètres de Difficulté Étendus

La difficulté détermine le seuil d'attaque par révélation :

| Difficulté | Timer | Max Révélations Sûres | Attaque à la | Coût Mana / paire | XP de base / paire |
|------------|-------|----------------------|--------------|-------------------|--------------------|
| **Easy**   | 15s   | 3                    | 4e           | 3                 | 1                  |
| **Normal** | 10s   | 2                    | 3e           | 2                 | 2                  |
| **Hard**   | 5s    | 1                    | 2e           | 1                 | 3                  |
| **Insane** | 5s    | 0 (attaque immédiate)| 1re          | 1                 | 3                  |

- **Max Révélations Sûres** : Nombre de révélations sûres par tuile créature avant d'atteindre 100 % d'agressivité (formule : `100 / (MaxSafeReveals + 1)` par révélation manuelle de cette entité).
- **Infobulles** : l'infobulle de choix de difficulté affiche désormais le **coût en mana par paire** (au lieu du multiplicateur d'agressivité `AggressionMult`, conservé en interne pour la variante `brave`) ; les infobulles des boutons contextuels utilisent le même `PairManaCost` pour MATCH.

### Gestion du Temps (Time Scaling)

Le compte à rebours s'adapte dynamiquement au contexte de jeu :

| Situation | Time Scale | Comportement |
|-----------|------------|--------------|
| **Grille vide** (aucune Resource/Creature) | 0.0 | Timer **arrêté** (`Stop()`) |
| **Prévisualisation** active (nouvelle zone) | 0.5 | Timer **ralenti 50%** |
| **Animation** en cours (flip, slide, attack) | 0.5 | Timer **ralenti 50%** |
| **Normal** | 1.0 | Vitesse normale |

Priorité : Grille vide > Animation/Preview > Normal.

### Internationalisation (I18N) & Multilingue

Le jeu intègre un système d'internationalisation léger et modulable :
- **Architecture I18N** (`internal/ui/i18n`) : Un gestionnaire thread-safe (`Manager`) qui charge les dictionnaire de traductions JSON embarqués dans le binaire (`internal/infrastructure/assets/locales/en.json` et `fr.json`).
- **Support des caractères accentués** : Intégration avec `text/v2` d'Ebiten. La mesure de largeur (`MeasureWidth`) calcule le nombre réel de runes UTF-8 (`utf8.RuneCountInString`), permettant un rendu et un alignement parfaits des caractères de la langue française (`é`, `à`, `ç`, `è`, `ê`, `î`, `ô`).
- **Adaptation dynamique du texte** : Utilitaire `WrapText` pour découper automatiquement les phrases longues sur plusieurs lignes selon la largeur des conteneurs UI.

### Correction : Toxicité Locale

Le système de toxicité (Dreamberry stade 4, etc.) ne s'applique maintenant que sur la **grille actuelle** du joueur. Les ressources toxiques sur d'autres grilles ne causent plus de dégâts.

### Correction : Déclencheurs de Mouvement par Grille

Les créatures avec déclencheurs `OnReveal`, `OnEcho`, `Proximity` ne réagissent plus qu'aux événements sur **leur propre grille**. Fini les Stone Wardens qui bougent dans toutes les zones quand le joueur révèle (0,0) quelque part.

### Système de Portail Portable

Le portail portable permet au joueur de s'extraire rapidement du plan actif.
- **Déploiement automatique** : Le portail se déploie sur la zone 3x3 **la moins coûteuse** de la grille courante (aucune entité ni obstruction si possible), sans choisir de case, et lance le timer d'extraction de 5 s. Avec du mana, il faut **sélectionner puis activer** le butin dans l'inventaire (comme les autres butins) ; à **mana zéro**, le déploiement se déclenche automatiquement sans clic. Cible toutes les grilles (zone de départ, d'arrivée, et zones intermédiaires).
- **Déclenchement à mana zéro (Aventure)** : dès que la jauge de mana tombe à zéro (plus aucune paire réalisable) et qu'un portail portable est en inventaire, `Application.autoDeployPortablePortalOnZeroMana()` le déploie automatiquement sur la zone la moins coûteuse et lance l'extraction (Fuite), sans attendre de clic.
- **Effet Séisme** : Lors de l'activation, toutes les entités présentes dans la zone 3x3 (9 cases) sont immédiatement supprimées pour libérer l'espace.
- **Pénalités** : Uniquement si la zone retenue contient des entités ou obstructions : **5 dégâts** (Rêve Brisé) + **Taxe Butin 50%** (perte aléatoire de la moitié de l'inventaire, appliquée au déploiement). Une zone vide ne coûte ni vie ni butin.
- **À la clôture (Fuite)** : indépendamment de la taxe butin, l'**XP conservée pour la sauvegarde** est divisée par 2 (`floor(RunExperience / 2)`, sans butin) ; le **score de fin de run** conserve l'intégralité de `RunExperience` plus la valeur des butins restants.
- **Feedback Visuel** : Un shader de type **Vortex** crée un tourbillon de distorsion centré sur le portail pendant toute la durée de l'extraction (5 secondes). Le déploiement étant automatique sur la zone la moins coûteuse, les pénalités sont évitées dès qu'une zone 3x3 vide existe.
- **Extraction** : Une fois déployé, un compte à rebours de 5 secondes se lance avant l'issue « Fuite ». Une **fenêtre de fin orange** dédiée s'affiche alors (titre « ÉVASION PAR PORTAIL ! », rappel de la taxe butin et de l'XP conservée ÷ 2, score de fin, boutons REJOUER / MENU), distincte de la fenêtre verte de Victoire et de l'écran rouge de Game Over.

### Boutons d'action réactifs du Playmat

Trois à quatre boutons fixes occupent les coins du Playmat (`MERGE` n'est pas affiché tant que son déblocage par victoires n'est pas atteint). Leur accessibilité est purement réactive ; tous les **boutons actifs** du jeu (y compris `M`, `F/W` et les boutons de fermeture) conservent leurs couleurs au repos et prennent la même palette au survol (fond `{60,60,90}`, bordure or `{255,220,100}`) ; un bouton inactif ne change jamais de couleur. Le bouton `F/W`, replacé **en haut à droite**, et la touche **F11** sont disponibles sur tous les écrans (titre, profils, tutoriel, jeu), avec infobulles pour `M`, `F/W` et les plateaux de navigation (« Aller à l'Est/au Sud/à l'Ouest/au Nord » + état ouvert/fermé/verrouillé) ; la fenêtre de changement de langue masque les infobulles de l'écran titre. Les touches `H`, `I`, `L`, `T` et `F12` ouvrent/ferment leur fenêtre et permettent de passer d'une fenêtre à l'autre ; ces fenêtres ont le même fond sombre que `T`, mettent le temps et la prévisualisation en pause et bloquent toute interaction avec le plateau (pas de survol ni de liseré sur les tuiles, pas de survol sur `M`/`F/W`, pas de sélection de tuile ; un clic à l'extérieur ferme seulement la fenêtre, sans déclencher d'interaction avec la tuile située dessous) :

| Bouton | Position | Comportement |
|--------|----------|--------------|
| **MATCH** | Haut-gauche | Capture la paire. Donne du butin (Loot). Actif quand 2+ tuiles retournées. |
| **SKIP** | Haut-droite | Referme les tuiles et consomme le tour. Actif uniquement quand 2+ tuiles sont retournées. |
| **TURN** | Bas-gauche | Force la fin du tour. **Désactivé** quand 2+ tuiles sont retournées (le joueur doit choisir entre MATCH/MERGE/SKIP). Toujours actif sinon. |
| **MERGE** | Bas-droite | Fusionne la paire en une version plus forte (Niveau +1). Se recache. Masqué tant que la fusion n'est pas débloquée (3 victoires Aventure), sinon actif quand 2+ tuiles retournées. |

**Cas particulier — piège isolé** : si et seulement si **une seule tuile révélée** est un piège, les positions **MATCH** et **MERGE** deviennent toutes deux **RETIRER** (*TAKE OFF* en anglais), avec le bouton logique `BtnTakeOff`, un coût de **3 mana + 1 sanité** et une infobulle dédiée (rôle + coût, sans risque). Le clic sur l'un de ces boutons, ou un second clic sur la tuile piège, retire l'entité et clôt le tour.

#### Remplissage des boutons (Timer)

Les boutons **SKIP** et **TURN** affichent un remplissage progressif correspondant au timer du tour :
- **Phase normale** : Remplissage violet (progression du timer)
- **Phase de panique** (< 3s) : Fond rouge d'alerte
- **Agnosia** : Le remplissage passe du Noir vers le Blanc, masquant progressivement le contenu du bouton
- **Victoire active** : Le remplissage de TURN est remplacé par le progress de la victoire (barre verte)

### Animations d'icônes de bouton

Lorsque le joueur clique sur un bouton d'action, les mini-silhouettes des entités affichées dans les cadres d'icônes du bouton jouent une animation :

| État | Bouton cible | Animation |
|------|-------------|-----------|
| 0 ou 1 tuile révélée | **TURN** | Le bouton pivotent (rotation 360°) et les silhouettes sont éjectées avec fondu sortante |
| 2+ tuiles révélées | **SKIP** | Le bouton pivotent (rotation 360°) et les silhouettes sont éjectées avec fondu sortante |
| MATCH/MERGE **valide** | **MATCH** ou **MERGE** | Les silhouettes se rapprochent du centre, se superposent, puis disparaissent en fondu |
| MATCH/MERGE **invalide** | **MATCH** ou **MERGE** | Les silhouettes se rapprochent brièvement, puis sont éjectées hors du cadre avec fondu sortante |

**Règle de suppression** : Quand un bouton joue son animation, les copies de silhouettes sur les 3 autres boutons disparaissent immédiatement. Seul le bouton activé garde ses silhouettes pendant l'animation.

**Déclencheurs** :
- Clic sur **SKIP** → animation sur SKIP (ID 1)
- Clic sur **TURN** → animation sur TURN (ID 2)
- Touche **Espace** → adapte le bouton selon l'état (SKIP si 2 tuiles, TURN sinon)
- **Timer expiré** → animation sur SKIP si 2+ tuiles révélées, sur TURN sinon

### Fusion et Cumul (MERGE vs MATCH)

Le système de progression immédiate sur le plateau repose sur le choix du joueur :
- **MERGE** : Fusionne deux tuiles identiques de même niveau.
    - **Coût** : `3 * (Niveau + 1)` mana + 1 sanité.
    - **Résultat** : Une tuile est absorbée, l'autre devient une version **Cumulée** supérieure (Niveau max 2).
    - **Conséquence** : Termine le tour et referme toutes les tuiles.
- **MATCH** : Capture une paire identique de même niveau.
    - **Coût** : `{Easy: 3, Normal/Arcade: 2, Hard/Insane: 1}` mana + 1 sanité.
    - **Résultat** : Les deux tuiles sont supprimées et transformées en **Butin** (Loot).
    - **Gain d'XP** : `XP de base de la difficulté × comboCount`, avec base `{Easy: 1, Normal/Arcade: 2, Hard/Insane: 3}`. La fusion suit la même règle, sans bonus lié au niveau de cumul.
    - **Scaling** : Un match de haut niveau produit un butin de plus grande valeur.
- **Révélation** : Retourner une tuile cumulée (Niv.1+) consomme du Mana égal à son niveau.

### Système de Score, Butin et Game Jolt

La progression du joueur est quantifiée par l'expérience (XP) acquise. À chaque fin de partie — **Victoire, Défaite (Mort), Fuite ou Abandon** (retour au menu) — deux grandeurs distinctes sont calculées :

#### 1. Score de fin de run (`FinalScore`)
Utilisé par Game Jolt, `drawGameOver()` et `renderVictoryWindow()` via l'unique source `internal/usecase/score.go` :
**`FinalScore = RunExperience (intacte, non divisée) + Σ LootValue(butins restants)`** (ressources et créatures).

- **Expérience en jeu** : `base(difficulté) × comboCount` par appairage ou fusion ; base `{Easy: 1, Normal/Arcade: 2, Hard/Insane: 3}`. L'énigme des obélisques ajoute `+500 XP` (exception documentée plus haut). `Player.GainExperience` est le seul point d'entrée de gain d'XP.
- **Paliers de niveau** : `25*level² + 75*level` → `100, 250, 450, 700, 1000, 1350` (boucle `for` : un gros gain peut déclencher plusieurs montées). Chaque `LevelUp()` donne `+10` PV max, `+10` Mana max, `MaxSanity` inchangée (`100`), et restaure `+5` PV, `+5` Mana, `+5` Santé mentale (clampée à `MaxSanity`).
- **Valeur du Butin** : Le butin sécurisé dans l'inventaire est converti selon son niveau de cumul :
    - **Niveau 0** : 10 XP
    - **Niveau 1** : 25 XP
    - **Niveau 2** : 50 XP
    - **Niveau 3** : 100 XP
    - *Formule : `(2^level * 100 + (2^(level-1) * 100 / 2)) / 10`, soit `2^level * 10 + 2^(level-1) * 5` pour level > 0.*
- Sur **Fuite**, la **Taxe Butin 50%** du portail portable réduit déjà l'inventaire au déploiement ; `RunExperience` reste intacte dans le score. Sur **Mort**, `RunExperience` reste intacte et le score vaut `RunExperience + Σ LootValue(inventaire restant)`.

#### 2. XP conservée / sauvegardée (`RetainedRunExperience`, sans butin)
Contribution de `RunExperience` ajoutée à la progression persistée (`TotalExperience`, niveau, maxima) et au cumul inter-runs `Meta.LastScore` / `Meta.MaxScore` :

| Issue | XP conservée | Effet sur `Meta.LastScore` / `MaxScore` (`TotalExperience`) |
|---|---|---|
| Victoire | `RunExperience` | cumul de l'XP complète de la run |
| Fuite (portail portable) | `floor(RunExperience / 2)` | cumul de la moitié de l'XP ; profil sauvegardé |
| Abandon | `0` | cumul antérieur inchangé |
| Mort (Défaite) | `0` | cumul antérieur inchangé |

Ces deux grandeurs sont volontairement distinctes : `Meta.LastScore` / `Meta.MaxScore` (affichés dans le menu des profils) sont un **cumul inter-runs sans butin**, tandis que le score de fin inclut l'XP complète et le butin. `applyRetainedExperienceOnce()` est appliqué une seule fois par run, avant les sauvegardes, sans modifier `RunExperience`.

- **Game Jolt (Social)** : Intégration automatique des sessions et des scores lorsque le jeu est hébergé sur Game Jolt. Deux tableaux distincts sont utilisés :
    - **Table "Main"** (ID `1094189`) : Pour les expéditions standards.
    - **Table "Arcade"** (ID `1097407`, anciennement "Playtest") : Pour le mode Arcade.
  Le score est soumis **dans tous les cas de fin** (une seule fois par partie, protégé contre les courses entre chemins de fin) avec le format `"<XP> XP | <Difficulté> | <Issue>"` (≤ 50 caractères, ex. `"1234 XP | Normal | Victoire"`). La difficulté vaut `Arcade`, `Easy`, `Normal`, `Hard` ou `Insane` ; l'issue vaut `Victoire` (portail de la zone de fin), `Fuite` (extraction via le **butin portail portable**, `OnEscape`), `Défaite` ou `Abandon` ; une défaite ou un abandon survenant après déploiement du butin portable est également qualifié de `Fuite`. Le champ numérique `sort` reste la valeur totale ; `ScoreAdd` est suivi de `SessionClose()` même en cas d'erreur, avec une attente bornée (2 s) lors du retour au menu.
- **Anti-Triche (Anti-Cheat)** :
    - L'utilisation de touches de debug (`B`, `F5-F10`, `C`), de boutons d'apparition de la console F12 ou de navigation rapide (`1-0`) active le flag de triche. `S` est réservé à la navigation Sud et n'active pas le flag.
    - Si la triche est détectée : la mention **"(triche détectée)"** apparaît en fin de partie et le score soumis à Game Jolt est forcé à **0 XP** avec le suffixe `" (triche)"` (pour respecter la limite de 50 caractères).
    - Le flag est réinitialisé à chaque nouvelle partie.

### Système de Combo (Juicy Combo)

Les associations consécutives déclenchent un système de combo qui récompense la précision et la mémoire. Le combo incrémente à chaque match ou fusion réussi et se réinitialise en cas d'erreur. Une paire de tuiles piège ne l'incrémente pas et ne le réinitialise pas : le compteur reste à son niveau actuel, sans bonus. En revanche, le bouton **RETIRER / TAKE OFF** (retrait d'une seule tuile piège) **brise le combo**.

#### Messages et Progression

| Combo Count | Message | Multiplicateur d'XP |
|-------------|---------|---------------------|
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

- **Base** : `1` (Easy), `2` (Normal/Arcade), `3` (Hard/Insane) XP par paire.
- **Synergie d'association** : Si le match implique plusieurs types d'association, le message est `"SYNERGY!"` (juiciness accrue), **sans bonus XP supplémentaire**.
- **Fusion** : la fusion suit exactement la même règle de combo, d'XP et de message juicy que l'appairage (`getJuicyMessage`), sans bonus lié au niveau de cumul ni libellé figé `"MERGE!"`.

#### Synergie d'orientation des tuiles (N, S, E, O)

Les orientations `entity.Facing.Orientation()` et la **parité « dos / envers » effective** `entity.Facing.IsMirrored()` des deux tuiles sont capturées **avant** `RemoveEntity()` (créatures et ressources) sous forme de snapshots immuables `entity.FacingSnapshot` (`facing`, `other_facing`, avec les clés historiques `orientation`/`other_orientation`/`mirrored`/`other_mirrored` conservées pour compatibilité) et transportées dans `TileMatched` / `TileMerged`. `entity.ClassifyOrientations` applique une priorité déterministe :
1. **Opposée** (`N/S`, `S/N`, `E/O`, `O/E`) ;
2. **Identique** (toutes égales et dans `{N,S,E,O}`) ;
3. **Perpendiculaire** (axes croisés) ;
4. **Autre** (diagonale D4 hors `{N,S,E,O}` ou payload absent).

| Difficulté | Identique | Opposée | Autre |
|------------|-----------|---------|-------|
| Easy | `+2` | `+1` | `+1` |
| Normal / Arcade | `+2` | `+1` | `+1` |
| Hard / Insane | `+2` | `-1` (plancher `0`) | `+1` |

`comboCount` reste un entier avec plancher strict `max(0, comboCount + delta)` ; l'XP gagnée vaut ensuite `base × comboCount`. Pour `Identique` et `Opposée`, un événement `OrientationSynergy` est émis **avant** la mise à jour du combo et le calcul de l'XP : le libellé s'affiche de façon **éphémère** (~60 frames) à la **même hauteur** que la zone combo, puis s'efface seul. Le message de combo (mot juicy et `xN` espacés, ex. `EXCELLENT!  x6`) reste **persistant** tant que le combo est actif et réapparaît dès l'expiration de la synergie ; `Perpendiculaire` / `Autre` n'affichent rien. Le tout est rendu dans un tampon clippé strictement aux bornes de `ComboZone`.

**Parité / miroir (affichage uniquement)** : l'axe de référence est le cap de la **première tuile A** (`N/S` vertical, `E/O` horizontal). Le composant ECS `component.Facing` (`Type() == "facing"`) stocke les **données pures** `{Transform, FlatFlipParity, AltSide}` ; la logique d'invariant est portée par le Value Object immuable `entity.Facing` : `IsMirrored() == AltSide`, avec `AltSide = AltSide_précédent || flatFlipParity != entity.IsMirrored(Transform)` et activation forcée lors d'une transition `Revealed → Hidden` sur `SlopeFlat`. **AltSide est collant / irréversible au clic** : une fois activé, ni `RevealTile` ni un changement de géométrie D4 (ex. `Rot90 → MirrorD1`) ne l'éteignent, ce qui supprime tout clignotement. `flatFlipParity` n'est basculée **que** lors de `Revealed → Hidden` sur `SlopeFlat` ; ni `RevealTile`, ni `Hidden → Revealed`, ni les mouvements de créatures ne la modifient. Les flips directionnels portent la réflexion dans `Transform`. `FacingSystem` (`world.Facing()`) est l'unique chemin d'écriture : il synchronise composant ECS et façade `BaseEntity.Facing` à partir du même VO (`ApplyFlip`, `Set`, `Register`) ; `FlipTile`, `RevealTile`, la rotation de grille, la séquence de structures et la fin d'animation de flip y passent exclusivement. La parité effective alimente les libellés `REFLET` / `REFLET OPPOSÉ` et la sélection d'icône `AltSide` (distincte de la tuile cachée), sans effet sur l'association ni sur le delta d'XP.

| Parité `(aFlipped, bFlipped)` | Relation | Axe `N/S` | Axe `E/O` |
|---|---|---|---|
| Identique (`==`, XNOR) | Identique / Opposée | `MÊME CAP` / `OPPOSÉ` | `MÊME CAP` / `OPPOSÉ` |
| Inversée (`!=`, XOR) | Identique | `REFLET` | `REFLET OPPOSÉ` |
| Inversée (`!=`, XOR) | Opposée | `REFLET OPPOSÉ` | `REFLET` |

La parité n'entre ni dans `Engine.strategies` / `TryAssociate` / `SYNERGIE !`, ni dans le delta ou l'XP.

> **Séparation XP en jeu vs Score de fin** : ces deltas et `base × comboCount` pilotent l'**XP gagnée en cours de run** (`RunExperience`, progression/niveaux). Le **score de fin de run** reste `RunExperience` intacte + `Σ LootValue` des butins restants (moitié des butins perdus sur portail portable), et l'**XP conservée/sauvegardée** reste Victoire `×1`, Fuite `floor(×0.5)`, Abandon/Mort `0` (sans butin). L'exception obélisque `+500 XP` est inchangée.

#### Niveaux de Juiciness (1-5)

La juiciness détermine l'intensité visuelle du message et évolue avec le combo :

| Condition | Juiciness |
|-----------|-----------|
| comboCount >= 1 (défaut) | 1 |
| comboCount > 2 | 2 |
| comboCount > 4 | 3 |
| comboCount > 7 | 4 |
| comboCount > 10 | 5 |

- **Bonus Synergie** : +1 à la juiciness (plafonné à 5).

#### Effets Visuels par Juiciness

| Juiciness | Fond | Couleur Texte | Animations |
|-----------|------|---------------|------------|
| 1 | Bleu-gris sombre | Blanc | — |
| 2 | Olive | Jaune | — |
| 3 | Orange foncé | Or | Tremblement léger (2px) |
| 4 | Rouge sombre | Rouge corail | Tremblement (4px) + particules orbitales |
| 5 | Violet sombre | Arc-en-ciel (HSV) | Tremblement fort (6px) + particules + text rainbow |

- **Slide-in** : Le message glisse de droite vers le centre (offset initial 100px, décroissance exponentielle ×0.85).
- **Outline** : Texte dessiné avec un contour noir 8-directions (1px) pour lisibilité.
- **Durée** : Le message persiste jusqu'à la fin du tour en cours (basé sur `TurnCreated`).

#### Conditions de Réinitialisation

Le combo se remet à zéro si :
- Le tour avance sans match valide (timeout ou tour forcé).
- Un match invalide inflige des dégâts (`reason: "invalid_match"`).
- Un skip de paire valide inflige des dégâts (`reason: "skipped_valid_match"`).

#### Zone d'Affichage (ComboZone)

Le message s'affiche dans une zone dédiée en haut à droite de l'écran :

| Constante | Valeur | Description |
|-----------|--------|-------------|
| `ComboZoneX` | 1000 | Position X (px) |
| `ComboZoneY` | 10 | Position Y (px) |
| `ComboZoneW` | 270 | Largeur (px) |
| `ComboZoneH` | 40 | Hauteur (px) |

La zone est toujours rendue (fond sombre + bordure) même sans combo actif, au-dessus des jauges.

### Feedback Visuel et Prudence (Hover)

L'interface assiste le joueur dans sa gestion des ressources via un système de **feedback dynamique au survol** :
- **Coûts et risques sur les jauges** : les coûts sont rendus en blanc plein ; les risques estimés sont rendus avec les assets blancs transparents `gauge_risk_low` / `gauge_risk_high`, alternés toutes 90 frames (~1,5 s). Ils suivent le sommet actuel de la partie remplie de la jauge.
- **Risque réel à l'expiration** : si le timer expire avec deux tuiles révélées, SKIP utilise la même logique pénalisante qu'un SKIP utilisateur.
- **Aucun risque sur END TURN** : terminer le tour avec 0 ou 1 tuile révélée n'expose à aucune pénalité ; l'infobulle du bouton TURN n'affiche donc jamais de ligne de risque.
- **Anti-Triche** : Aucun feedback de coût n'est affiché au survol des tuiles cachées pour éviter de divulguer des informations sur leur nature (créature vs ressource).
- **Rendu Sélectif** : Les tuiles cumulées n'apparaissent plus grandes et dorées que lorsqu'elles sont **Révélées**. À l'état caché, elles sont identiques aux tuiles normales. **Liseré de cumul** : Les tuiles cumulées révélées affichent un liseré en forme d'**octogone + pointes** (niv. 1 : octogone vert ; niv. 2 : octogone + 4 pointes cardinales dorées ; niv. 3+ : + 4 pointes diagonales, orange puis rouge). Le fond de couleur de l'entité (créature ou ressource) remplit l'intérieur du liseré, avec la silhouette dessinée par-dessus ; le contour suit le tilt 3D, la rotation du plateau et l'échelle de cumul. Les tuiles cachées restent sans liseré. Dans les boutons contextuels, le **cadre de l'asset** adopte la même forme selon le niveau de cumul (carré → octogone → pointes), sans changement de couleur.

### Cadres d'Action (Tile Action Frames)

Un système de **cadres colorés** guide le joueur en indiquant l'état d'interaction possible sur chaque tuile. Le rendu est **hybride** :

| Situation | Affichage |
|-----------|-----------|
| **1ère tuile révélée ce tour** | Cadre **vert permanent** — montre ce que le joueur a fait |
| **Survol d'une tuile** | Cadre coloré selon l'état d'action |
| **Autres tuiles** | Aucun cadre |

#### Couleurs des cadres

| Couleur | État | Condition |
|---------|------|-----------|
| **Vert** | Interactive | Tuile cachée, non bloquée, mana suffisant, tour disponible |
| **Rouge** | Impossible | Tuile révélée/appairée/bloquée, mana insuffisant, 2 tuiles déjà révélées, traitement en cours |
| **Orange** | Indisponible | Immunité active (Shadowstalker), créature en mouvement sur la case |

#### Logique d'évaluation

L'état est calculé par `computeTileActionState()` dans `handler.go` en croisant les mêmes conditions que `RevealTileCommand.CanExecute()` :
- `isProcessing` → Rouge (flip en cours)
- `ImmunityTurns > 0` → Orange
- Entité en mouvement (`moving_animation`) → Orange
- `Revealed` / `Matched` / `Blocked` → Rouge
- `len(revealedEntities) >= 2` → Rouge
- Mana insuffisant pour tuile cumulée → Rouge
- Piège révélé avec 1 seule tuile révélée → Vert (défaussable)
- Sinon → Vert

### Notifications Défilantes (HUD)

Pour maintenir l'immersion tout en informant le joueur, le HUD intègre deux zones de messages dynamiques :
- **Zone Gauche (Portrait/Inventaire)** : Messages narratifs et effets d'objets (ex: "Vous vous sentez évanescent", "Vous êtes déboussolé.", "Vous toussez du sang.", "La mémoire revient...", "NIVEAU X ATTEINT !").
- **Zone Droite (Jauges/Minimap)** : Événements de combat et erreurs (ex: "CONFRONTATION ! -5 HP", "TOXICITÉ ! -X HP", "AMNÉSIE ! X tours.", "MATCH INVALIDE !", "MATCH IGNORE !").
- **Comportement** : Les messages utilisent une file d'attente pour éviter les chevauchements et défilent de droite à gauche une seule fois avant de disparaître. La vitesse de défilement est contrôlable via `MessageSpeed` dans la console de debug (F12).

### Troubles cognitifs (Status Effects)

Le joueur peut subir des altérations mentales qui déforment radicalement l'interface lorsqu'une attaque de créature le touche :

- **Aphasia** (Echo Hound) – Les labels des boutons (MATCH, SKIP, etc.) se brouillent avec des symboles et des chiffres ("B0uT0N", "@A#C*") qui changent toutes les 0.5 secondes. Le texte subit également une pulsation instable en taille.
- **Ataxia** (Burrower) – Les boutons d'action entrent en mode **"Tape-taupe" (Whack-a-mole)**. Ils sortent brutalement de l'écran par le haut ou le bas, changent de position cible aléatoirement parmi les 4 coins, puis reviennent en glissant. Chaque bouton est désynchronisé. Adopte le thème visuel du **Désert** (ocre/sable).
- **Agnosia** (Moss Monkey) – Rend les boutons visuellement indifférenciés via un **Thème Monochrome standardisé**. Les boutons deviennent noirs avec un contenu blanc, et leurs labels affichent tous **"BOUTON"**.
- **Effacement par le Timer** (Agnosia) – La jauge de remplissage du timer s'applique aux 4 boutons et progresse du **Noir vers le BLANC**. À 100%, elle masque totalement le texte et l'icône, rendant le bouton anonyme.
- **Amnesia** (Specter) – Les tuiles butins sont face cachée. Déclenché par le Spectre lorsqu'une attaque touche le joueur ou la proximité d'une void bloom. Les tuiles de l'inventaire se retournent vers une direction dictée par l'ancrage du joueur (le Spectre "frotte" les objets dans le sens de son passage). Les infobulles de butin masquent alors le nom (« Butin inconnu ») et remplacent la description d'effet par « Le souvenir m'échappe... », y compris pour le portail portable. Affiche "AMNÉSIE ! X tours." sur la zone droite et "Vous avez du mal à vous souvenir." sur la zone gauche. À la fin, "La mémoire revient..." et l'inventaire est révélé automatiquement.
- **Vertige** (Fleeing Sprite) – Le monde tourne autour de vous. Déclenche un shader de **distorsion radiale** avec aberration chromatique (séparation R/G/B) et pulsation de panique. Les couleurs se séparent et l'image tremble, simulant une désorientation visuelle.
- **Inversion** (Flutterwing) – Les couleurs s'inversent dans une palette psychédélique, rendant la lecture du plateau plus difficile (2 tours).

Ces effets sont interceptés par le système de rendu **avant** l'affichage, forçant le joueur à lutter contre sa propre interface.

### État Évanescent (Bonus Shadowstalker)

L'utilisation d'un butin de Shadowstalker permet de passer entre les plans :
- **Protection** : Immunité totale aux dégâts pendant 1 tour.
- **Feedback** : Le cadre de survol et de sélection sur la grille devient **gris pierre**.
- **Message** : "Vous vous sentez évanescent."

### Vision des Intentions (Bonus Fleeing Sprite)

L'utilisation d'un butin de Fleeing Sprite illumine les dangers :
- **Effet** : Rend visible les zones de menace de toutes les créatures de la grille pour 1 tour.
- **Feedback** : Affiche des arcs blancs entre les créatures et les cases qu'elles ciblent.
- **Message** : "L'éclat du Fleeing Sprite révèle les intentions de vos prédateurs."

## Verbes

Pour le joueur :Pendant les parties (Actions directes)

* Dévoiler : Révéler le contenu d’une tuile face cachée (consomme du temps ou du mana).
* Prendre : Collecter des éléments ou capturer des créatures simples via l’identification d’une paire identique.
* Associer : Créer un lien entre deux tuiles identiques pour synthétiser des composants ou capturer des entités.
* Utiliser : Activer un outil, une ressource consommable ou une capacité de créature (ex: cri de l'Echo Hound) pour modifier le plateau ou protéger ses statistiques. Nécessite une confirmation par un second clic sur l'objet sélectionné.
* Déployer portail : Activer un portail portable pour créer une zone de dégagement 3x3 et initier l’extraction du plan.
* S’extraire : Initier la fin de l’incursion pour sécuriser le butin avant l’épuisement des ressources de survie.

Entre les parties (Méta-progression)

* Commencer : Choisir une destination onirique et lancer une nouvelle session d'exploration.
* Échanger : Troc ou vente des ressources collectées contre des devises ou des objets rares.
* Allouer : Distribuer les gains au foyer pour répondre aux besoins de la famille (nourriture, dettes, santé).
* Apprendre : Investir dans des compétences pour débloquer de nouveaux types d'associations ou améliorer les résistances du héros.
* Équiper : Préparer son inventaire et ses outils en fonction des dangers prévus pour la prochaine mission.

Savoir du joueur (Apprentissage et Déduction)

* Identifier : Reconnaître le stade de maturation d'une ressource (du bourgeon au fruit gâté) pour optimiser le moment de la récolte.
* Déchiffrer : Interpréter les indices visuels dissimulés sur le recto/verso des tuiles ou dans l'arrière-plan pour deviner le contenu caché.
* Prédire : Anticiper le comportement d'une créature ou l'évolution d'un cycle environnemental en fonction de l'expérience acquise.
* Distinguer : Différencier une opportunité d'un danger (piège) grâce à l'observation de détails subtils sur le plateau de jeu.

Pour les créatures :

* Se placer : se positionner au départ.
* Se déplacer : changer position au cours de la partie.
* Fuir: quitter la zone de jeu.
* Attaquer: infliger des dégâts au joueur.
* Altérer : modifie le statut du joueur, transforme l'environnement.
* Transformer : Agir sur les ressources pour les faire évoluer, les dégrader ou modifier leur accessibilité (ex: polliniser, briser, fertiliser).
* Marquer : Laisser des traces persistantes de son passage sur le plateau (empreintes, griffures), offrant au joueur des indices sur sa position ou son trajet.

### Système de Déplacement Avancé

Les créatures disposent d'un système de mouvement configurable avec les paramètres suivants :

#### Déclencheurs (quand se déplacer)
- **Passif** : Aucun mouvement
- **Auto** : À la fin de chaque tour
- **Vue** : Dès que révélée
- **Echo** : Quand une autre tuile est révélée
- **Proximité** : Si action dans un rayon de N cases

#### Navigation (où aller)
- **Errance** : Direction aléatoire
- **Patrouille** : Suit un itinéraire défini
- **Orientation** : Selon la direction du regard
- **Relatif** : Par rapport à son orientation absolue (avance, saute si bloqué)
- **Attraction** : Vise une cible spécifique
- **Répulsion** : S'éloigne d'une cible

#### Modes de déplacement
- **Normal** : Déplacement visible (le joueur voit le mouvement
- **Swap** : Échange de place avec la cible
- **Over** : Calque supérieur (vol, effets de surface)
- **Under** : Calque inférieur (fouissage, traces profondes)

### Traces et Indices Environnementaux

Les créatures laissent derrière elles des traces qui respectent des règles de placement précises sur les calques de rendu :

- **Boue (Mud)** : Rendu sur le calque **Under**, positionné exactement entre deux cases (interstice) et orienté selon la direction du mouvement.
- **Herbe Brisée (Broken Grass)** : Rendu sur le calque **Under**, marquant la case d'origine du déplacement.
- **Griffures (Claws)** : Rendu sur le calque **Over**, marquant la case de destination (impact).
- **Empreintes (Footprints)** : Rendu sur le calque **Normal**, apparaissant sous les tuiles physiques pour simuler le passage au sol.
- **Rayons d'Attaque (Intent Beam)** : Rendu sur le calque **Over**, positionné entre la créature et sa cible. Rouge pour une attaque réussie, Blanc pour une simple zone de menace.

Toutes les traces s'adaptent dynamiquement à la distance entre les cases, qu'il s'agisse d'un plateau 3x3 ou 6x6.

#### Indicateur de position du joueur

Le joueur dispose d'un indicateur visuel persistant montrant sa position actuelle sur le plateau :
- **Création** : L'indicateur est placé sur le bord extérieur de la tuile où le joueur se trouve (position actuelle grid + ancrage).
- **Position** : L'indicateur pointe vers le centre de la tuile et suit la position périphérique du joueur (là où il clique pour révéler).
- **Fin de tour** :
  - Si le joueur s'est déplacé (a cliqué sur au moins une tuile) : l'indicateur est mis à jour vers la nouvelle position.
  - Si le joueur n'a pas bougé (passé son tour sans cliquer) : l'indicateur est conservé.

### Bestiaire

| Créature | Biome | Déclencheur | Navigation | Mode | Collision | Agressivité Base (inactive) | Description |
----------|-------|-------------|------------|------|-----------|------------------|-------------|
| **Lumifly** | Global | Auto | Attraction (baie) | Over | Glisse | 0 | Insecte lumineux qui vole au-dessus du plateau. Régresse les plantes (décrémente leur stade) au lieu de les polliniser. S'énerve près de Dreamberries toxiques. |
| **Shadowstalker** | Global | Proximité (4) | Attraction joueur | Swap | Rebond | 80 | Prédateur qui chasse discrètement le joueur. Échange de place avec la cible (swap validé : pas de doublon créature/ressource). |
| **Burrower** | Désert | Auto | Relatif | Under | Phase (terre) | 20 | Créature fouisseuse qui se cache sous terre (Exclusif). |
| **Specter** | Grotte | Echo | Errance | Under | Phase (murs) | 60 | Fantôme qui traverse les murs (Exclusif). |
| **Stonewarden** | Global | Vue | Orientation | Normal | Stop | 40 | Gardien immobile qui patrouille si révélé. Son attaque déclenche un séisme de rotation (90°) avec un effet visuel de ghost shader. |
| **Echo Hound** | Marais | Auto | Relatif | Swap | Rebond | 50 | Chien rapide qui échange de place avec la cible et rebondit 180° quand bloqué (Exclusif). |
| **Moss Monkey** | Forêt | Proximité (4) | Target Empty | Normal | Glisse | 0 (dynamique) | Saboteur qui rebouche les cases vides. Agressivité = % cases vides. Fuit si saturé. |
| **Flutterwing** | Global | Proximité (2) | Répulsion joueur | Over | Glisse | 0 | Créature timide dont l'essence apaise l'esprit. Attaque : **Inversion** (couleurs psychédéliques). |
| **Fleeing Sprite** | Global | Proximité (3) | Répulsion joueur | Normal | Glisse | 0 | Étincelle d'énergie vive qui fuit le joueur. Attaque : **Vertige** (distorsion + aberration chromatique). Butin : Vision des Intentions (révèle les zones de menace). |

### Système de Cycle Cyclique (Lifecycle)

Les ressources peuvent désormais suivre un **cycle circulaire** au lieu d'un cycle linéaire :

- **Cycle linéaire (défaut)** : Les ressources progressent de stade en stade jusqu'au stade maximum.
- **Cycle circulaire** : Les ressources progressent normalement, mais atteignent le stade maximum, elles **reviennent au stade 0** (bourgeon) au lieu de rester bloquées. La propagation a lieu **au début du dernier stade** avant le reset du cycle.

| Ressource | Cycle | Comportement |
|-----------|-------|--------------|
| **Dreamberry** | Circulaire | Bourgeon → Fleur → Fruit → Gâté → Bourgeon (reset) |
| Autres ressources | Linéaire | Progression standard |

### Effet Lumifly (Onde Lumineuse dorée)

L'utilisation d'un butin Lumifly déclenche une **onde lumineuse dorée** depuis chaque créature Lumifly présente sur la grille :

- **Rayon** : Calculé selon la diagonale d'une case (`√2`). Niveau 0 : ~1 diagonale, Niveau 3 : ~1.5 diagonales.
- **Durée de l'onde animée** : 0.5s + 0.25s par niveau.
- **Silhouettes dorées** : Les silhouettes des entités cachées révélées par l'onde persistent jusqu'à la **fin du tour restant** (pas la durée totale du tour).
- **Transformation D4** : Les silhouettes et les croix des tuiles suivent la transformation géométrique de l'entité.
- **Rendu** : Shader dédié (`lumifly.kage`) avec anneau lumineux, trail exponentiel et silhouettes dorées à 55% d'opacité.

### Marques de Tuiles (Croix)

Chaque tuile possède une **croix (X)** comme marque visuelle de repérage :

- **Tuile cachée** : Croix en haut à gauche (même position sur tous les biomes).
- **Tuile révélée** : Croix en haut à gauche (même position que le dos).
- **Transformation D4** : Les croix suivent la rotation/miroir de l'entité via les UVs transformés.
- **Silhouette sur le dos** : Chaque tuile affiche la silhouette de son entité en transparence sur le dos, utilisée par le shader Lumifly pour les effets de révélation.

### Botanique et Minéralogie

| Ressource | Biome | Effet du Butin | Description |
|-----------|-------|----------------|-------------|
| **Dreamberry** | Global | +5 Mana | Baie onirique violette. Toxique au stade 4 (Poison). Cycle cyclique : revient au bourgeon après le stade gâté. |
| **Moonstone** | Global | +5 Sanité | Pierre de lune bleutée, stabilise l'esprit. |
| **Whispering Herb** | Global | Lore | Herbe murmurante, révèle des secrets. |
| **Crystal Shard** | Global | +5 Santé | Éclat de cristal, régénère les tissus. |
| **Moss Truffle** | Forêt | +15 Santé | Truffe rare poussant sous la mousse (Exclusif). |
| **Void Bloom** | Grotte | +15 Sanité | Fleur indigo défiant les lois de la physique (Exclusif). |
| **Echo Crystal** | Marais | +15 Mana | Cristal résonnant avec les courants éthérés (Exclusif). |
| **Sand Core** | Désert | +5 All Stats | Noyau d'énergie pure extrait du sable (Exclusif). |

Pour les ressources :

* Mûrir / Maturer : Évoluer d'un stade initial (ex: bourgeon) vers un stade optimal (ex: fruit mûr) puis vers un stade dégradé (ex: fruit gâté), changeant ainsi sa valeur et ses propriétés d'association.
* Se propager : S'étendre aux tuiles adjacentes (uniquement directions cardinales) si certaines conditions sont remplies. Une faible probabilité (5%) de stérilité peut freiner cette expansion.
* Réagir : Modifier son état au contact d'un autre élément ou d'une créature (ex: une ressource qui "éclot" si une créature pollinisatrice passe dessus).
* Se dégrader : Perdre en qualité ou disparaître si elle n'est pas récoltée à temps ou si le plan devient instable.
* Rayonner : Laisser filtrer des indices visuels sur l'arrière-plan ou le verso de la tuile (ex: une ressource luminescente qui "brille" légèrement à travers la carte face cachée).
* S'altérer : Changer de nature sous l'influence d'un événement climatique ou psychique (ex: un minerai qui devient instable ou explosif).


Verbes de l'Environnement (Décors et Structures)

* Dissimuler : Masquer la présence d'une créature ou d'une ressource (ex: de hautes herbes ou un brouillard psychique sur la tuile).
* Abriter / Révéler : Servir de refuge à une entité (ex: le terrier). Si le refuge est dévoilé en même temps que l'entité, celle-ci est débusquée.
* Déclencher (Trigger) : Activer un événement si une condition est remplie (ex: si le terrier ET la créature sont visibles, la créature fuit).
* Entraver : Restreindre les mouvements des créatures ou l'accès du joueur à certaines tuiles (ex: ronces, rochers).

### Note aux collaborateurs

Ce document pose des piliers mécaniques et narratifs. Tout le reste, l'esthétique précise, le bestiaire, les collectables, les ressources, l’écosystème, l’environnement, la structure des plans parallèles, l’histoire, les personnages, les lieux, etc...,  est un espace ouvert à vos idées et à votre expertise.

---

## Design et travaux préparatoires

[Consulter le tableau blanc sur Figma.](https://www.figma.com/design/Pzh46PCN6sdWgwqBhf8bvn/Jeux-Vid%C3%A9o?node-id=325-2&t=69lWglExoEjbC8O1-1)

---

## Installation & lancement

### Prérequis

* go

### Récupérer le projet

* cloner le dépôt
* Installer les dépendances

```bash
go mod download
```

### Lancer le projet

```bash
# Mode normal
go run ./cmd/game

# Mode debug (avec logs détaillés)
go run ./cmd/game -debug

# Build production
go build -o game ./cmd/game
./game
```

### Compiler pour le Web (WASM)

Pour générer le fichier WebAssembly (compatible avec Itch.io ou Game Jolt), utilisez les commandes suivantes (PowerShell) :

```powershell
# 1. On renomme temporairement le fichier de ressources Windows
Rename-Item ./cmd/game/rsrc.syso rsrc.syso.bak

# 2. On compile pour le WebAssembly (Standard)
$env:GOOS="js"; $env:GOARCH="wasm"; go build -o game.wasm ./cmd/game

# 3. Version Game Jolt (avec injection sécurisée des clés)
# Remplacez VOTRE_ID et VOTRE_CLE par vos identifiants réels
go build -ldflags="-s -w -X 'github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/gamejolt.GameID=VOTRE_ID' -X 'github.com/LIannhic/hunter-gatherers-concentration/internal/infrastructure/gamejolt.PrivateKey=VOTRE_CLE'" -o game_gamejolt.wasm ./cmd/game

# 4. On restaure le fichier de ressources
Rename-Item ./cmd/game/rsrc.syso.bak rsrc.syso
```

### Sauvegardes et Persistance

Le jeu prend en charge la persistance des données avec une séparation stricte entre les sauvegardes de partie et la configuration générale :

#### 1. Sauvegardes de Partie (Slots 1 à 3)
- **Desktop** : Les sauvegardes sont stockées dans le dossier `./saves/slot_1.json` .. `slot_3.json` au format JSON.
- **Web (WASM)** : Les sauvegardes utilisent le `LocalStorage` du navigateur (`hgc_save_slot_1` .. `3`).
- **Game Jolt (Social)** : Intégration automatique des sessions et des scores (XP Totale) lorsque le jeu est hébergé sur Game Jolt.

#### 2. Configuration Générale du Jeu (`UserConfig` / `ConfigStore`)
Distincte des parties jouées, la configuration générale conserve les préférences globales du joueur :
- **Desktop** : Stockée dans le fichier `./config.json` (à côté du dossier `./saves`).
- **Web (WASM)** : Stockée dans le `LocalStorage` (`hgc_user_config`).
- **Paramètres conservés** : `title_buttons_revealed` (état de révélation des boutons d'action sur l'écran titre), `language` (langue choisie), `tutorial_max_level` (niveau maximal débloqué dans le tutoriel, 1 à 12) et `selected_slot` (emplacement de profil actif, de 1 à 3).
- **Sélection de profil** : cliquer sur un cadre de profil active cet emplacement sans lancer de partie. Le bouton `LANCER` (centré dans sa zone) lance une partie sur cet emplacement ; lorsqu'un autre emplacement est choisi depuis ce bouton, il devient également la sélection persistante. Le choix est enregistré dans `config.json` / `LocalStorage` et restauré au démarrage.
- **Première utilisation d'un emplacement** : `LANCER` sur un emplacement vide demande d'abord la difficulté, puis crée la partie avec cette difficulté. L'Arcade reste isolée des profils Aventure et ne crée/modifie pas la difficulté d'un emplacement vide.
- **Aventure depuis l'écran titre** : le bouton principal Aventure utilise l'emplacement sélectionné (et non automatiquement le dernier emplacement modifié).
- **Progression du joueur** : l'XP conservée pour la sauvegarde suit l'issue (`Victoire: RunExperience`, `Fuite: floor(RunExperience/2)`, `Abandon/Mort: 0`, sans butin) ; le niveau et `TotalExperience` sont ajustés en conséquence. Seules l'XP gagnée durant la run (`RunExperience`) et le niveau sont affichés dans le portrait ; le score de fin (Game Jolt, écrans) conserve `RunExperience` intacte + valeur des butins restants. À chaque lancement, les jauges de vie, mana et santé mentale sont remises à leur maximum.
- **Bouton MERGE** : l'action n'est affichée que lorsque son mécanisme est débloqué par la condition de victoire configurée.
- **Indépendance** : La suppression des sauvegardes de partie ne réinitialise pas la configuration générale, et inversement.


### Contrôles

#### Jeu de base (Actions directes)

| Action | Touche / Geste |
|--------|--------|
| Révéler tuile | Relâchement Clic gauche / Doigt (Plateau) |
| Sélectionner tuile révélée | Relâchement Clic gauche / Doigt (Tuile révélée) |
| Désélectionner / Annuler | Échap / Tap hors inventaire (annule le mode suppression) |
| Skip (si 2 tuiles révélées) | Espace ou Bouton SKIP |
| Fin de tour forcée | Espace (sans match en cours) ou Bouton TURN |
| Naviguer entre les zones | Flèches ou ZQSD / WASD / Clic Sortie |
| Rotation plateau (Visuel) | + (Horaire) / - (Anti-horaire) — déclenche un effet de séisme visuel (ghost shader 90°) |
| Reset rotation | R — réinitialise la rotation avec l'angle correspondant (1, 2 ou 3 × 90°) |
| Basculer Plein Écran | F11 ou Bouton F/W (Portrait) |

Le bas du cadre **Portrait** affiche l'objectif courant : **`Objectif : Changer de zone`** dans la zone de commencement et dans toute zone vide (aucune créature/ressource appairable), **`Objectif : Partir du plan`** dans la zone de fin, et sinon l'objectif de paires (`Objectif : Fais X paires (d/X)`) calculé depuis `NavThreshold` via `World.RequiredPairsForNavigation()`. Une paire = 2 tuiles appairées ou fusionnées (`+1` dans `MatchedTargetsCount`, somme des matchs et des fusions, pièges exclus) ; le seuil est **calculé une seule fois à l'entrée de la zone** en Aventure (propagation et changement de difficulté ne le modifient plus) et le compteur peut le dépasser (`4/3`, `5/3`) ; la navigation s'ouvre dès que `MatchedTargetsCount >= Objectif` (`5/5` avec des fusions uniquement, sans paire supplémentaire) ; en **Arcade**, l'objectif et les paires faites sont **réinitialisés à chaque `SpawnPairs`** (`0/X`, avec `X` = paires de créatures/ressources actuellement disponibles ; les pièges n'entrent ni dans `X` ni dans `d`, la propagation seule ne modifie rien). Le mode Arcade étant une grille unique sans changement de zone, il n'a ni navigation forcée ni plateau de sortie ouvert. Les rappels « WASD/ZQSD: Navigate » et « SPACE: End » ont été retirés du portrait.
L'infobulle de la **Minimap** compte les **plateaux de navigation reliés et révélés** (1 par voie réelle, pas 1 par tuile du domino) : la zone de commencement, pourtant ouverte sur 4 plateaux, n'affiche ainsi que sa seule voie de sortie.
| Aide | H |
| Réafficher le message de bienvenue | F8 (fenêtre affichée automatiquement à la première partie) |

#### Gestion et Inventaire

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

> **Infobulles** : au survol souris uniquement (curseur réellement actif ; le suivi du pointeur démarre dès la première frame, y compris sans `config.json`, pour que les infobulles de difficulté s'affichent au tout premier lancement) ; en tactile, elles n'apparaissent que sur **appui long** (`OnLongPressTooltip`), jamais à la position figée du curseur, et se ferment automatiquement ~0,5 s après le relâchement du doigt. Aucune infobulle n'est affichée sur les boutons de l'écran titre tant qu'ils ne sont pas à 100 % de visibilité/activité.

> **Jouabilité tactile** : le clic droit n'est plus utilisé. Le bouton **X** ne déclenche plus « supprimer tout » : il active le mode suppression et reste isolé de la grille d'inventaire qu'il recouvre (aucune sélection d'usage, survol, appui long ou défilement ne peut démarrer sur le X). Le système distingue `GetInteractionPosition()` à l'appui et `GetReleasePosition()` au relâchement (via `TouchPositionInPreviousTick` et la dernière position du geste) pour que tuiles, boutons d'action et sorties répondent au tap comme au clic gauche.
| Statistiques des zones | I |
| Détails Inventaire | L |
| Atlas des Assets (Toggle) | T |
| Pagination Atlas | Boutons [PRECEDENT] / [SUIVANT] |
| Bascule Recto ↔ AltSide | Clic sur le cadre d'une icône de créature/ressource (badge `ALT`, cadre orange ; flèches de stade prioritaires) |
| Fermer Atlas | Bouton [X] ou T |

#### Paramètres et Debug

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
| Changer de grille active | 1 à 9 |
| Retour menu / Abandon | Échap |
| Remplir Inventaire (Debug) | B |

> **Règle des paires** : tous les spawns debug créent des paires (2 entités identiques sur 2 cases distinctes), jamais une apparition partielle s'il reste moins de 2 cases libres ou pas assez pour toutes les espèces autorisées. La touche **S** est désormais réservée à la navigation Sud ; les spawns qui lui étaient attribués sont accessibles via les boutons de la console **F12** (placés sous la liste des filtres, le panneau « MEMORY / LOOT » étant décalé vers la droite). La liste de filtres F12 ne contient que les **18 entités apparaissables** (9 créatures, 8 ressources, piège) : les structures et portails, dépourvus de `MatchID` et non spawnables, en ont été retirés ; la tuile orpheline documentée plus haut est conservée.

#### Tutoriel

| Action | Geste |
|--------|-------|
| Choisir l'orientation | Clic sur la tuile, dans le secteur du sens de bascule souhaité |
| Sélectionner un niveau | Boutons latéraux `N1` à `N10` (niveaux débloqués) |
| Retour à l'écran du tutoriel | Bouton « `< RETOUR` » en haut à gauche (comme sur les écrans Profils et Tutoriel) |

