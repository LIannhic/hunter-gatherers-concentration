# Assets - Hunter Gatherers Concentration

⚠️ **ATTENTION : ASSETS TEMPORAIRES / PLACEHOLDERS**

Tous les assets visuels actuels sont **générés procéduralement par le code** et servent de 
**placeholders temporaires** pour le développement. Ils seront remplacés par des assets
finaux (sprites, pixel art, illustrations) avant la release.

## Statut des Assets

 Type | Statut | Priorité | Notes |
------|--------|----------|-------|
 Tuiles avec thèmes | 🟡 Temporaire | Moyenne | Thèmes : Default, Forest, Cave, Desert, Swamp |
 Ressources | 🟡 Temporaire | Haute | Génération procédurale avec stades de maturation |
 Créatures | 🟡 Temporaire | Haute | Génération procédurale avec comportements |
 Traces (Tracks) | 🟡 Temporaire | Moyenne | Boue, griffures, herbe brisée, empreintes, rayons |
 Audio | 🟡 Temporaire | Moyenne | Non implémenté |

## Avantages des Assets Temporaires

- ✅ **Développement rapide** - Pas besoin d'attendre les assets finaux
- ✅ **Pas de dépendances** - Aucun fichier externe à gérer
- ✅ **Taille réduite** - Génération à la volée
- ✅ **Modifiables** - Ajustement facile via code (Paramètres et Palettes)
- ✅ **Libres de droit** - CC0 / Domaine public

## Remplacement futur par des Assets Finaux

À ce stade, le gestionnaire d'assets génère toutes les ressources procéduralement : aucun dossier
`assets/images/` ni chargement externe de fichiers images n'est prévu dans l'arborescence actuelle.
La mention d'un éventuel chargement via `ebitenutil.NewImageFromFile` est donc une piste d'intégration
future, pas un mécanisme déjà disponible.

Lorsqu'une intégration externe sera mise en place, il faudra notamment :

1. Ajouter les fichiers dans un emplacement explicitement retenu pour les assets embarqués ou externes.
2. Adapter `internal/infrastructure/assets/manager.go` pour charger ces fichiers.
3. Conserver la génération procédurale comme fallback si les fichiers sont absents ou invalides.

## 🎨 Nature des Assets

Contrairement à de nombreux jeux qui utilisent des images externes, tous les graphiques de ce jeu sont créés dynamiquement via des algorithmes de génération procédurale. Cela signifie :

- ✅ **Aucune dépendance externe** - Pas de fichiers image à gérer
- ✅ **Taille réduite** - Le code génère les images à la volée
- ✅ **Modifiable à l'infini** - Changez les paramètres pour obtenir des variantes
- ✅ **Libre de droit garanti** - Vous êtes propriétaire du code générateur

## 🗂️ Structure des Assets

Le gestionnaire d'assets (`internal/infrastructure/assets/manager.go`) centralise la génération et le cache.

### 1. Tuiles de Jeu (`tiles.go`)

Les tuiles utilisent un système de thèmes pour s'adapter à différents environnements :

 Thème | Description | Utilisation |
-------|-------------|-------------|
 `default` | Bleu-violet classique | Grille par défaut |
 `forest` | Vert naturel | Forêts, bois |
 `cave` | Sombre gris-violet | Cavernes, grottes |
 `desert` | Jaune/Orange sable | Déserts, dunes |
 `swamp` | Vert mystique / Ocre | Marais, zones humides |

Chaque thème définit des couleurs pour les états : `Hidden`, `Revealed`, `Matched`, `Blocked`, `Sealed`, `Trap`.

### 2. Ressources (`resources.go`)

Les icônes de ressources supportent des variantes selon leur stade de maturation.

 Ressource | Description | Stades supportés |
-----------|-------------|------------------|
 `dreamberry` | Baie onirique violette | bourgeon, fleur, fruit, gâté |
 `moonstone` | Pierre de lune bleutée | - |
 `whispering_herb` | Herbe murmurante | graine, pousse, mature |
 `crystal_shard` | Éclat de cristal | - |
 `moss_truffle` | Truffe de mousse | - |
 `void_bloom` | Fleur du vide | - |
 `echo_crystal` | Cristal d'écho | - |
 `sand_core` | Noyau de sable | - |

### 3. Créatures (`creatures.go`)

 Icône | Description | Palette |
-------|-------------|---------|
 `lumifly` | Luciole lumineuse | Jaune doré |
 `shadowstalker` | Rôdeur des ombres | Violet sombre |
 `burrower` | Fouisseur terrestre | Brun terreux |
 `flutterwing` | Papillon aérien | Bleu ciel |
 `specter` | Spectre spectral | Cyan pâle |
 `echo_hound` | Chien résonnant | Bleu profond |
 `moss_monkey` | Singe de mousse | Vert mousse |
 `stonewarden` | Gardien de pierre | Gris roc |
 `fleeing_sprite` | Esprit fuyant | Blanc étincelant |

### 4. Silhouettes (`silhouettes.go`)

Les silhouettes sont des versions simplifiées des icônes, utilisées pour les effets de révélation (shader Lumifly) et le rendu sur le dos des tuiles.

 **Silhouette** | Description | Couleur |
----------------|-------------|---------|
 `silhouette_creature_*` | Silhouettes de créatures | Couleur originale de l'espèce |
 `silhouette_resource_*` | Silhouettes de ressources | Couleur originale du type |

- **Original Colors** : Contrairement aux anciennes silhouettes monochromes (blanc), les silhouettes actuelles conservent les couleurs originales des entités pour permettre au shader de les manipuler librement.
- **Fonctionnement** : Les silhouettes sont pré-générées à l'initialisation et mises en cache dans l'atlas.
- **Accès** : `GetCreatureSilhouette(species)` et `GetResourceSilhouette(type, stage)`.

### 4. Traces et Indices (`tracks.go`)

Les créatures et le joueur marquent le terrain via des entités de traces :
- `mud` : Boue (Calque Under)
- `claws` : Griffures (Calque Over)
- `broken_grass` : Herbe brisée (Calque Under)
- `footprints` : Empreintes du joueur (Calque Normal)
- `nav_footprints` : Empreintes de navigation (Calque Over) — réutilise le sprite `footprints`, placement et orientation gérés côté renderer
- `tile_exit_*` : Tuile de sortie (navigation) avec demi-flèche. Variantes de couleur pour l'animation de pulsation : `tile_exit_green_*`, `tile_exit_blue_*`, `tile_exit_amber_*` (Calque Over)
- `intent_beam` : Rayon d'intention d'attaque (rouge, impact sur le joueur) (Calque Over)
- `intent_beam_white` : Rayon de menace (blanc, simple zone d'intention) (Calque Over)

### 4bis. Indications du Tutoriel (`tutorial.go`)

Huit flèches convergentes générées procéduralement (`tutorial_indicator_n`, `_ne`, `_e`, `_se`, `_s`, `_sw`, `_w`, `_nw`), dimensionnées à la taille de la tuile et affichées autour de la tuile centrale du tutoriel. `GetTutorialIndicator(direction)` retourne le sprite correspondant, avec repli sur `default` pour une direction invalide.

### 5. Structures (`structures.go`)

- `dolmen` : Bloc de pierre rituel (Bloquant)
- `obelisk` : Monolithe ancien (Bloquant)
- `portal` : Portail de zone (Départ/Fin)
- `exit` : Indicateur de sortie de navigation

## 🔍 Atlas des Assets

Le jeu inclut un outil de visualisation intégré pour les développeurs, accessible via la touche **T**.

- **Visualisation** : Affiche les icônes de toutes les tuiles, créatures, ressources et traces.
- **Pagination** : Navigation fluide via des boutons **[PRECEDENT]** et **[SUIVANT]** (15 assets par page).
- **Labels** : Affiche le nom de l'asset et sa clé technique nettoyée (ex: `LUMIFLY` au lieu de `creature_lumifly`).
- **Bascule Recto ↔ AltSide** : un clic sur le cadre d'une icône de créature ou de ressource affiche son `AltSide` (envers distinct, sans yeux / ordre de tracé inversé pour les créatures, couture d'envers pour les ressources) ; un second clic revient au recto. Le cadre passe à l'orange avec le badge `ALT`. Les tuiles (dont `tile_hidden`) et traces ne basculent pas — l'AltSide n'est jamais la tuile cachée. Les flèches de stade restent prioritaires sur le cadre.
- **Style** : Interface cohérente avec les autres fenêtres modales (bouton de fermeture [X], bordures thématiques).

## 🎮 Utilisation dans le Code

```go
// Obtenir le manager d'assets
manager := assets.NewManager()

// Obtenir une tuile avec thème (ex: forêt)
tileImg := manager.GetTileImage("hidden", "forest")

// Obtenir une icône de ressource avec stade précis
berryImg := manager.GetResourceIcon("dreamberry", "fruit")

// Obtenir une icône de créature
flyImg := manager.GetCreatureIcon("lumifly")
```

## 📄 Licence

Tous les assets générés par ce code sont dans le domaine public.
Vous êtes libres de les utiliser, modifier et distribuer à des fins commerciales ou personnelles sans attribution.

## 🔧 Fichiers Source

- `manager.go` - Gestionnaire principal et cache
- `tiles.go` - Génération des tuiles et thèmes
- `resources.go` - Icônes de ressources (Palettes et Stades)
- `creatures.go` - Icônes de créatures
- `structures.go` - Génération des décors fixes
- `tracks.go` - Traces environnementales

## 🎵 Conseils pour l'Audio (Musiques et Sons)

L'implémentation audio n'est pas encore finalisée, mais voici quelques recommandations pour les futurs assets :

- **Format** : Utilisez de préférence le format `.ogg` (Vorbis) pour les musiques (meilleure compression) et `.wav` (PCM) pour les bruitages courts (réactivité).
- **Boucles** : Assurez-vous que les musiques d'ambiance de biome peuvent boucler parfaitement sans coupure audible.
- **Identité sonore** : Chaque biome gagnerait à avoir sa propre nappe sonore (ex: vent sableux pour le désert, échos lointains pour la grotte).
- **Feedback** : Les sons de "Flip" et de "Match" sont cruciaux pour le game-feel ; ils doivent être courts et satisfaisants.

## 🔗 Ressources Utiles

Voici quelques sites recommandés pour trouver des assets de qualité (images et sons) sous licence libre (CC0 / Public Domain) :

- [Itch.io (Asset Packs)](https://itch.io/game-assets/free) - Excellent pour le pixel art et les musiques indies.
- [OpenGameArt](https://opengameart.org/) - La référence pour les ressources open-source.
- [Kenney.nl](https://kenney.nl/assets) - Des assets de haute qualité, très cohérents visuellement.
- [Sonniss (GDC Bundles)](https://sonniss.com/gameaudiobundles) - Énormes bibliothèques de bruitages pros gratuites.
- [Freesound.org](https://freesound.org/) - Base de données communautaire de sons (vérifiez bien les licences).
