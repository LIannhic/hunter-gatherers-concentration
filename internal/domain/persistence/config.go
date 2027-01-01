package persistence

// UserConfig regroupe la configuration générale du jeu, distincte des
// sauvegardes de partie (slots 1-3). Elle est sérialisée dans un fichier
// (desktop) ou une clé de stockage (Web) propre à la config.
type UserConfig struct {
	// TitleButtonsRevealed indique que les boutons de l'écran titre ont
	// atteint leur opacité finale (4 flips effectués). Une fois à true,
	// les boutons sont pleinement visibles et cliquables à chaque lancement.
	TitleButtonsRevealed bool `json:"title_buttons_revealed"`

	// Language stocke le code de langue choisi par l'utilisateur (ex: "en", "fr").
	// Vide = langue par défaut de l'i18n Manager ("en").
	Language string `json:"language"`

	// TutorialMaxLevel stocke le niveau le plus élevé débloqué dans le module
	// Tutoriel (orientation & bascule). Permet de reprendre là où le joueur
	// s'est arrêté entre deux lancements du jeu.
	TutorialMaxLevel int `json:"tutorial_max_level"`

	// SelectedSlot stocke l'emplacement de profil sélectionné (1 à 3).
	// Il est restauré au démarrage et mis à jour lors de l'activation d'un profil.
	SelectedSlot int `json:"selected_slot"`

	// WelcomeShown indique que la fenêtre de bienvenue a déjà été affichée
	// lors de la première partie (F8 permet de la réafficher).
	WelcomeShown bool `json:"welcome_shown"`
}

// ConfigStore définit les opérations de persistance de la configuration
// générale. L'implémentation technique (JSON, LocalStorage) se trouve
// dans la couche infrastructure, comme pour Repository.
type ConfigStore interface {
	// Load récupère la configuration. Une erreur (fichier absent, corrompu)
	// doit être renvoyée telle quelle ; l'appelant décide du repli.
	Load() (*UserConfig, error)

	// Save enregistre la configuration.
	Save(cfg *UserConfig) error
}
