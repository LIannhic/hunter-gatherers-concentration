package renderer

import (
	"fmt"
	"image/color"

	"github.com/LIannhic/hunter-gatherers-concentration/internal/domain/persistence"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/i18n"
	"github.com/LIannhic/hunter-gatherers-concentration/internal/ui/textutil"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// SaveMenuAction représente l'action choisie dans le menu
type SaveMenuAction struct {
	Type SaveMenuActionType
	Slot int
}

type SaveMenuActionType int

const (
	ActionNone SaveMenuActionType = iota
	ActionLoad
	ActionNew
	ActionDelete
	ActionBack
	ActionChangeDifficulty
	ActionSelectSlot
)

// SaveMenu gère l'affichage de la sélection des sauvegardes
type SaveMenu struct {
	width, height int
	visible       bool
	metas         []persistence.Metadata
	overlay       *ebiten.Image
	activeSlot    int

	// État interne pour la confirmation
	confirmDeleteSlot int

	// Zones cliquables
	slotRects   []Rect
	deleteRects []Rect
	diffRects   []Rect
	selectRects []Rect
	backRect    Rect
}

func NewSaveMenu() *SaveMenu {
	sm := &SaveMenu{
		width:   1280,
		height:  720,
		overlay: ebiten.NewImage(1280, 720),
		slotRects: []Rect{
			{X: 365, Y: 130, W: 500, H: 175},
			{X: 365, Y: 315, W: 500, H: 175},
			{X: 365, Y: 500, W: 500, H: 175},
		},
		deleteRects: []Rect{
			{X: 875, Y: 130, W: 40, H: 175},
			{X: 875, Y: 315, W: 40, H: 175},
			{X: 875, Y: 500, W: 40, H: 175},
		},
		diffRects: []Rect{
			{X: 745, Y: 140, W: 110, H: 30},
			{X: 745, Y: 325, W: 110, H: 30},
			{X: 745, Y: 510, W: 110, H: 30},
		},
		selectRects: []Rect{
			{X: 745, Y: 265, W: 110, H: 30},
			{X: 745, Y: 450, W: 110, H: 30},
			{X: 745, Y: 635, W: 110, H: 30},
		},
		// Même position et taille que le bouton BACK de l'écran Tutoriel.
		backRect: Rect{X: 30, Y: 30, W: 120, H: 56},
	}
	return sm
}

func (m *SaveMenu) SetVisible(v bool) {
	m.visible = v
	if !v {
		m.confirmDeleteSlot = 0
	}
}

func (m *SaveMenu) IsVisible() bool { return m.visible }

func (m *SaveMenu) UpdateMetas(metas []persistence.Metadata) {
	m.metas = metas
}

func (m *SaveMenu) SetActiveSlot(slot int) {
	m.activeSlot = slot
}

func (m *SaveMenu) GetActiveSlot() int {
	return m.activeSlot
}

func (m *SaveMenu) Render(screen *ebiten.Image) {
	if !m.visible {
		return
	}

	// Fond semi-transparent
	m.overlay.Clear()
	m.overlay.Fill(color.RGBA{0, 0, 0, 220})
	screen.DrawImage(m.overlay, nil)

	// Bouton plein écran F/W commun à tous les écrans.
	ui.DrawFullscreenButton(screen)

	// Titre
	textutil.Draw(screen, i18n.T("profile.title"), 640-textutil.MeasureWidth(i18n.T("profile.title"))/2, 125, color.RGBA{200, 180, 100, 255})

	// Bouton Retour
	m.drawBackButton(screen)

	// Slots
	for i := 1; i <= 3; i++ {
		m.drawSlot(screen, i)
	}

	// Message de confirmation
	if m.confirmDeleteSlot > 0 {
		m.drawConfirmation(screen)
	}
}

func (m *SaveMenu) isHovered(r Rect) bool {
	x, y := ebiten.CursorPosition()
	return r.Contains(x, y)
}

func (m *SaveMenu) drawBackButton(screen *ebiten.Image) {
	var fill, stroke color.Color = color.RGBA{40, 40, 60, 255}, color.White
	if m.isHovered(m.backRect) {
		fill, stroke = ui.ButtonHoverFill, ui.ButtonHoverStroke
	}
	vector.FillRect(screen, float32(m.backRect.X), float32(m.backRect.Y), float32(m.backRect.W), float32(m.backRect.H), fill, true)
	vector.StrokeRect(screen, float32(m.backRect.X), float32(m.backRect.Y), float32(m.backRect.W), float32(m.backRect.H), 2, stroke, true)
	backLabel := i18n.T("profile.back")
	textutil.Draw(screen, backLabel,
		m.backRect.X+(m.backRect.W-textutil.MeasureWidth(backLabel))/2,
		m.backRect.Y+m.backRect.H/2+6, color.White)
}

func (m *SaveMenu) drawSlot(screen *ebiten.Image, id int) {
	r := m.slotRects[id-1]
	var slotMeta *persistence.Metadata
	for _, meta := range m.metas {
		if meta.SlotID == id {
			slotMeta = &meta
			break
		}
	}

	// Fond du slot
	bgColor := color.RGBA{30, 30, 35, 255}
	borderColor := color.RGBA{80, 80, 90, 255}
	if slotMeta != nil {
		borderColor = color.RGBA{100, 150, 255, 255}
	}
	if m.activeSlot == id {
		borderColor = color.RGBA{230, 180, 70, 255}
	}

	vector.FillRect(screen, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), bgColor, true)
	vector.StrokeRect(screen, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), 2, borderColor, true)

	// Bouton de lancement de l'emplacement. La sélection seule reste assurée
	// par le clic sur le cadre; ce bouton lance explicitement une partie.
	sr := m.selectRects[id-1]
	selFill := color.RGBA{50, 50, 60, 255}
	if m.activeSlot == id {
		selFill = color.RGBA{110, 80, 30, 255}
	}
	selStroke := borderColor
	if m.isHovered(sr) {
		selFill, selStroke = ui.ButtonHoverFill, ui.ButtonHoverStroke
	}
	selLabel := i18n.T("profile.launch")
	vector.FillRect(screen, float32(sr.X), float32(sr.Y), float32(sr.W), float32(sr.H), selFill, true)
	vector.StrokeRect(screen, float32(sr.X), float32(sr.Y), float32(sr.W), float32(sr.H), 1, selStroke, true)
	labelX := sr.X + (sr.W-textutil.MeasureWidth(selLabel))/2
	labelY := sr.Y + (sr.H+10)/2
	textutil.Draw(screen, selLabel, labelX, labelY, color.White)

	if slotMeta == nil {
		textutil.Draw(screen, fmt.Sprintf(i18n.T("profile.empty_slot"), id), r.X+20, r.Y+85, color.Gray{150})
		textutil.Draw(screen, i18n.T("profile.new"), r.X+200, r.Y+85, color.White)
	} else {
		// Infos slot
		titleColor := color.RGBA{100, 150, 255, 255}
		textutil.Draw(screen, fmt.Sprintf("SLOT %d - %s", id, slotMeta.Difficulty), r.X+20, r.Y+30, titleColor)

		createdStr := slotMeta.CreatedAt.Format("02/01/2006")
		textutil.Draw(screen, i18n.T("profile.created")+createdStr, r.X+20, r.Y+51, color.Gray{150})

		dateStr := slotMeta.UpdatedAt.Format("02/01/2006 15:04")
		textutil.Draw(screen, i18n.T("profile.last_played")+dateStr, r.X+20, r.Y+72, color.White)

		playtimeStr := formatDuration(slotMeta.TotalPlaytime)
		textutil.Draw(screen, i18n.T("profile.playtime")+playtimeStr, r.X+20, r.Y+93, color.RGBA{200, 200, 100, 255})

		stats := fmt.Sprintf(i18n.T("profile.expeditions_deaths"), slotMeta.SessionCount, slotMeta.DeathCount)
		textutil.Draw(screen, stats, r.X+20, r.Y+114, color.Gray{180})
		textutil.Draw(screen, fmt.Sprintf(i18n.T("profile.victories"), slotMeta.VictoryCount), r.X+20, r.Y+135, color.RGBA{200, 180, 100, 255})

		// Aligné sur le texte du bouton LAUNCH (sr.Y + (sr.H+10)/2 = r.Y+155).
		scoreStr := fmt.Sprintf(i18n.T("profile.score"), slotMeta.MaxScore, slotMeta.LastScore)
		textutil.Draw(screen, scoreStr, r.X+20, r.Y+155, color.RGBA{100, 200, 100, 255})

		// Bouton Difficulté (texte à r.Y+30, aligné sur "SLOT X - ...").
		dr := m.diffRects[id-1]
		diffFill, diffStroke := color.RGBA{60, 60, 100, 255}, color.RGBA{200, 200, 255, 255}
		if m.isHovered(dr) {
			diffFill, diffStroke = ui.ButtonHoverFill, ui.ButtonHoverStroke
		}
		vector.FillRect(screen, float32(dr.X), float32(dr.Y), float32(dr.W), float32(dr.H), diffFill, true)
		vector.StrokeRect(screen, float32(dr.X), float32(dr.Y), float32(dr.W), float32(dr.H), 1, diffStroke, true)
		textutil.Draw(screen, i18n.T("profile.difficulty"), dr.X+15, dr.Y+20, color.White)

		// Bouton Supprimer (X)
		dlr := m.deleteRects[id-1]
		delStroke := color.RGBA{0, 0, 0, 0}
		if m.isHovered(dlr) {
			delStroke = ui.ButtonHoverStroke
		}
		vector.FillRect(screen, float32(dlr.X), float32(dlr.Y), float32(dlr.W), float32(dlr.H), color.RGBA{80, 30, 30, 255}, true)
		if delStroke.A > 0 {
			vector.StrokeRect(screen, float32(dlr.X), float32(dlr.Y), float32(dlr.W), float32(dlr.H), 2, delStroke, true)
		}
		textutil.Draw(screen, i18n.T("btn.close"), dlr.X+15, dlr.Y+85, color.White)
	}
}

func formatDuration(seconds float64) string {
	h := int(seconds) / 3600
	m := (int(seconds) % 3600) / 60
	s := int(seconds) % 60
	return fmt.Sprintf("%02dh %02dm %02ds", h, m, s)
}

func (m *SaveMenu) drawConfirmation(screen *ebiten.Image) {
	// Simple overlay box
	cw, ch := 400, 150
	cx, cy := (m.width-cw)/2, (m.height-ch)/2
	vector.FillRect(screen, float32(cx), float32(cy), float32(cw), float32(ch), color.RGBA{40, 20, 20, 255}, true)
	vector.StrokeRect(screen, float32(cx), float32(cy), float32(cw), float32(ch), 2, color.RGBA{255, 0, 0, 255}, true)

	msg := fmt.Sprintf(i18n.T("profile.delete_confirm"), m.confirmDeleteSlot)
	textutil.Draw(screen, msg, cx+100, cy+50, color.White)
	textutil.Draw(screen, i18n.T("profile.delete_hint1"), cx+60, cy+80, color.Gray{150})
	textutil.Draw(screen, i18n.T("profile.delete_hint2"), cx+60, cy+100, color.Gray{150})
}

// HandleClick traite le clic et retourne l'action
func (m *SaveMenu) HandleClick(x, y int) SaveMenuAction {
	if !m.visible {
		return SaveMenuAction{Type: ActionNone}
	}
	if ui.IsFullscreenButtonAt(x, y) {
		ui.ToggleFullscreen()
		return SaveMenuAction{Type: ActionNone}
	}

	// Si confirmation en cours
	if m.confirmDeleteSlot > 0 {
		dr := m.deleteRects[m.confirmDeleteSlot-1]
		if x >= dr.X && x <= dr.X+dr.W && y >= dr.Y && y <= dr.Y+dr.H {
			slot := m.confirmDeleteSlot
			m.confirmDeleteSlot = 0
			return SaveMenuAction{Type: ActionDelete, Slot: slot}
		}
		m.confirmDeleteSlot = 0
		return SaveMenuAction{Type: ActionNone}
	}

	// Bouton Retour
	if m.backRect.Contains(x, y) {
		return SaveMenuAction{Type: ActionBack}
	}

	// Clic sur Slots
	for i := 1; i <= 3; i++ {
		// Supprimer ?
		dlr := m.deleteRects[i-1]
		if dlr.Contains(x, y) {
			// Vérifier si le slot existe
			for _, meta := range m.metas {
				if meta.SlotID == i {
					m.confirmDeleteSlot = i
					return SaveMenuAction{Type: ActionNone}
				}
			}
		}

		// Difficulté ?
		diffr := m.diffRects[i-1]
		if diffr.Contains(x, y) {
			// Vérifier si le slot existe
			for _, meta := range m.metas {
				if meta.SlotID == i {
					return SaveMenuAction{Type: ActionChangeDifficulty, Slot: i}
				}
			}
		}

		// Lancer une partie sur cet emplacement.
		selr := m.selectRects[i-1]
		if selr.Contains(x, y) {
			for _, meta := range m.metas {
				if meta.SlotID == i {
					return SaveMenuAction{Type: ActionLoad, Slot: i}
				}
			}
			return SaveMenuAction{Type: ActionNew, Slot: i}
		}

		// Tout le cadre active le profil, sans charger ni lancer de partie.
		sr := m.slotRects[i-1]
		if sr.Contains(x, y) {
			return SaveMenuAction{Type: ActionSelectSlot, Slot: i}
		}
	}

	return SaveMenuAction{Type: ActionNone}
}
