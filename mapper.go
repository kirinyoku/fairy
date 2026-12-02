package fairy

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/kirinyoku/enkanetwork-go/client/zzz"
	"github.com/kirinyoku/fairy/internal/store"
)

// profileMapper is responsible for translating raw EnkaNetwork API data into
// clean fairy domain models using a specific language and metadata store.
type profileMapper struct {
	store store.MetadataStore
	lang  Language
}

// newMapper creates a new mapper instance.
func newMapper(s store.MetadataStore, lang Language) *profileMapper {
	return &profileMapper{
		store: s,
		lang:  lang,
	}
}

// ToProfile converts a raw zzz.Profile into an enriched Profile.
func (m *profileMapper) ToProfile(raw *zzz.Profile) (*Profile, error) {
	if raw == nil {
		return nil, fmt.Errorf("%w: raw profile is nil", ErrEnrichment)
	}

	p := &Profile{
		Region: mapRegion(raw.Region),
		TTL:    raw.TTL,
		Agents: make([]Agent, 0),
	}

	if raw.PlayerInfo.SocialDetail != nil {
		if pd := raw.PlayerInfo.SocialDetail.ProfileDetail; pd != nil {
			p.Nickname = pd.Nickname
			p.InterknotLevel = pd.Level
			p.UID = strconv.FormatInt(pd.UID, 10)

			p.Title = m.mapTitle(pd)
			p.Avatar = m.mapAvatar(pd.ProfileID, pd.AvatarID)
			p.Namecard = m.mapNamecard(pd.CallingCardID)
		}

		p.Badges = make([]Badge, 0, len(raw.PlayerInfo.SocialDetail.MedalList))
		for _, rawMedal := range raw.PlayerInfo.SocialDetail.MedalList {
			if badge := m.mapBadge(rawMedal); badge != nil {
				p.Badges = append(p.Badges, *badge)
			}
		}
	}

	if raw.PlayerInfo.ShowcaseDetail != nil {
		p.Agents = make([]Agent, 0, len(raw.PlayerInfo.ShowcaseDetail.AvatarList))
		for _, rawAvatar := range raw.PlayerInfo.ShowcaseDetail.AvatarList {
			agent := m.ToAgent(&rawAvatar)
			if agent != nil {
				p.Agents = append(p.Agents, *agent)
			}
		}
	}

	return p, nil
}

func (m *profileMapper) mapTitle(pd *zzz.ProfileDetail) *Title {
	if pd == nil {
		return nil
	}

	titleID := pd.Title
	var args []string

	if pd.TitleInfo != nil {
		if pd.TitleInfo.FullTitle != 0 {
			titleID = pd.TitleInfo.FullTitle
		} else if pd.TitleInfo.Title != 0 {
			titleID = pd.TitleInfo.Title
		}
		for _, arg := range pd.TitleInfo.Args {
			args = append(args, fmt.Sprintf("%v", arg))
		}
	}

	if titleID == 0 {
		return nil
	}

	meta, ok := m.store.TitleMeta(titleID)
	if !ok && pd.TitleInfo != nil && pd.TitleInfo.Title != 0 && pd.TitleInfo.Title != titleID {
		meta, ok = m.store.TitleMeta(pd.TitleInfo.Title)
	}

	if !ok {
		return &Title{ID: titleID}
	}

	text := m.store.Localize(meta.TitleText, string(m.lang))
	if len(args) > 0 {
		replacements := make([]string, 0, len(args)*2)
		for i, arg := range args {
			replacements = append(replacements, "{"+strconv.Itoa(i)+"}", arg)
		}
		text = strings.NewReplacer(replacements...).Replace(text)
	}

	return &Title{
		ID:             titleID,
		Text:           text,
		PrimaryColor:   meta.ColorA,
		SecondaryColor: meta.ColorB,
	}
}

func (m *profileMapper) mapAvatar(profileID, avatarID int) *Avatar {
	if meta, ok := m.store.PfpMeta(profileID); ok && meta.Icon != "" {
		return &Avatar{
			ID:  profileID,
			URL: buildEnkaURL(meta.Icon),
		}
	}
	if meta, ok := m.store.PfpMeta(avatarID); ok && meta.Icon != "" {
		return &Avatar{
			ID:  avatarID,
			URL: buildEnkaURL(meta.Icon),
		}
	}
	if avatarMeta, ok := m.store.AvatarMeta(avatarID); ok && avatarMeta.CircleIcon != "" {
		return &Avatar{
			ID:  avatarID,
			URL: buildEnkaURL(avatarMeta.CircleIcon),
		}
	}
	if skinMeta, ok := m.store.SkinMeta(avatarID); ok && skinMeta.Icon != "" {
		return &Avatar{
			ID:  avatarID,
			URL: buildEnkaURL(skinMeta.Icon),
		}
	}
	if defaultSkin, ok := m.store.DefaultSkinMeta(avatarID); ok && defaultSkin.Icon != "" {
		return &Avatar{
			ID:  avatarID,
			URL: buildEnkaURL(defaultSkin.Icon),
		}
	}
	return &Avatar{ID: profileID}
}

func (m *profileMapper) mapNamecard(id int) *Namecard {
	meta, ok := m.store.NamecardMeta(id)
	if !ok {
		return &Namecard{ID: id}
	}
	return &Namecard{
		ID:  id,
		URL: buildEnkaURL(meta.Icon),
	}
}

func (m *profileMapper) mapBadge(raw zzz.Medal) *Badge {
	meta, ok := m.store.MedalMeta(raw.MedalIcon)
	if !ok {
		return &Badge{ID: raw.MedalIcon, Value: raw.Value}
	}
	return &Badge{
		ID:      raw.MedalIcon,
		Title:   m.store.Localize(meta.Name, string(m.lang)),
		Value:   raw.Value,
		IconURL: buildEnkaURL(meta.Icon),
	}
}

// ToAgent converts a raw zzz.AvatarData into an enriched Agent.
// The mapping pipeline performs the following steps:
// 1. Basic properties mapping (Level, Promotion, etc.)
// 2. Metadata lookup (Name, Attribute, Specialty) with fallback to "Unknown"
// 3. Skin resolution (equipped vs default)
// 4. Equipment mapping (W-Engine and Drive Discs)
// 5. Set bonus calculation based on equipped Discs
// 6. Skill level mapping (handling mismatches between raw levels and template skills)
// 7. Final stat calculation.
func (m *profileMapper) ToAgent(raw *zzz.AvatarData) *Agent {
	if raw == nil {
		return nil
	}

	meta, ok := m.store.AvatarMeta(raw.ID)
	if !ok {
		return nil
	}

	highlightProps := make([]PropertyID, 0, len(meta.HighlightProps))
	for _, p := range meta.HighlightProps {
		highlightProps = append(highlightProps, PropertyID(p))
	}

	agent := &Agent{
		ID:                   raw.ID,
		Level:                raw.Level,
		Promotion:            raw.PromotionLevel,
		MindscapeCinema:      raw.TalentLevel,
		CoreSkillEnhancement: raw.CoreSkillEnhancement,
		Name:                 m.store.Localize(meta.Name, string(m.lang)),
		Rarity:               mapRarity(meta.Rarity),
		SplashArtURL:         buildEnkaURL(meta.Image),
		Specialty:            Specialty(meta.ProfessionType),
		SpecialtyName:        m.store.Localize(mapSpecialtyLocKey(meta.ProfessionType), string(m.lang)),
		HighlightProps:       highlightProps,
		RecommendedSubStats:  AgentRecommendedSubStats(raw.ID),
	}

	if len(meta.ElementTypes) > 0 {
		agent.Attribute = mapRawToAttribute(meta.ElementTypes[0])
		agent.AttributeName = m.store.Localize("ElementType_"+meta.ElementTypes[0], string(m.lang))
	}

	var skinMeta store.SkinMeta
	var foundSkin bool
	if raw.SkinID != 0 {
		skinMeta, foundSkin = m.store.SkinMeta(raw.SkinID)
	} else {
		skinMeta, foundSkin = m.store.DefaultSkinMeta(raw.ID)
	}

	if foundSkin {
		agent.Skin = &Skin{
			ID:           skinMeta.Id,
			Name:         m.store.Localize(skinMeta.NameKey, string(m.lang)),
			Description:  m.store.Localize(skinMeta.DescKey, string(m.lang)),
			SplashArtURL: buildEnkaURL(skinMeta.Icon),
		}
	}

	if raw.Weapon != nil {
		agent.WEngine = m.mapWEngine(raw.Weapon)
	}

	discs := make([]DriveDisc, 0, len(raw.EquippedList))
	for _, eq := range raw.EquippedList {
		if eq.Equipment != nil {
			disc := m.mapDriveDisc(eq.Equipment, eq.Slot)
			if disc != nil {
				discs = append(discs, *disc)
			}
		}
	}
	agent.DriveDiscs = DriveDiscs{
		Slots:      discs,
		SetBonuses: m.detectSetBonuses(discs),
	}

	agent.Skills = m.mapAgentSkills(raw)

	if msMeta, ok := m.store.AvatarMindscapesMeta(raw.ID); ok {
		mindscapes := make([]MindscapeNode, 0, len(msMeta))
		for _, mn := range msMeta {
			node := MindscapeNode{
				Rank:        mn.Rank,
				Name:        m.store.Localize(mn.TitleKey, string(m.lang)),
				Description: m.store.Localize(mn.DescKey, string(m.lang)),
				Unlocked:    raw.TalentLevel >= mn.Rank,
			}
			node.FormattedHTML = node.FormatHTML()
			mindscapes = append(mindscapes, node)
		}
		agent.Mindscapes = mindscapes
	}

	agent.PotentialVision = m.mapAgentPotentialVision(raw)

	// Calculate final stats
	calculateAgentStats(agent, m.store)

	// Populate enriched JSON fields out-of-the-box
	agent.SkillGroups = groupAgentSkills(agent.Skills)
	agent.UIStats = formatAgentUIStats(agent, m.store, m.lang)

	return agent
}

func (m *profileMapper) mapAgentSkills(raw *zzz.AvatarData) []Skill {
	skillsMeta, ok := m.store.AvatarSkillsMeta(raw.ID)
	if !ok {
		return nil
	}

	levels := make(map[int]int)
	for _, sl := range raw.SkillLevelList {
		levels[sl.Index] = sl.Level
	}

	skills := make([]Skill, 0, len(skillsMeta))
	for _, sm := range skillsMeta {
		skType := SkillType(sm.Type)
		if !skType.IsValid() {
			skType = detectSkillType(sm.NameKey)
		}
		lvl := 0
		switch skType {
		case SkillTypeBasic:
			lvl = levels[skillIndexBasic]
		case SkillTypeDodge:
			lvl = levels[skillIndexDodge]
		case SkillTypeAssist:
			lvl = levels[skillIndexAssist]
		case SkillTypeSpecial:
			lvl = levels[skillIndexSpecial]
		case SkillTypeChain:
			if l, ok := levels[skillIndexChain]; ok {
				lvl = l
			} else {
				lvl = levels[skillIndexChainAlt]
			}
		case SkillTypePassive:
			lvl = raw.CoreSkillEnhancement
		}

		typeName := m.getSkillTypeName(skType)

		params := make([]SkillParam, 0, len(sm.Params))
		for _, p := range sm.Params {
			val := m.evaluateSkillParamFormula(p.Formula, lvl)
			name := m.store.Localize(p.NameKey, string(m.lang))
			if val != "" && name != "" {
				params = append(params, SkillParam{
					Name:  name,
					Value: val,
				})
			}
		}

		sk := Skill{
			Level:       lvl,
			Name:        m.store.Localize(sm.NameKey, string(m.lang)),
			Description: m.store.Localize(sm.DescKey, string(m.lang)),
			Type:        skType,
			TypeName:    typeName,
			Params:      params,
		}
		sk.FormattedHTML = sk.FormatHTML()
		skills = append(skills, sk)
	}
	return skills
}

func (m *profileMapper) mapAgentPotentialVision(raw *zzz.AvatarData) *PotentialVision {
	pvMeta, ok := m.store.AvatarPotentialVisionsMeta(raw.ID)
	if !ok {
		return nil
	}

	isUnlocked := false
	if raw.IsUpgradeUnlocked != nil {
		isUnlocked = *raw.IsUpgradeUnlocked
	} else if raw.UpgradeID > 0 {
		isUnlocked = true
	}

	pvNodes := make([]PotentialVisionNode, 0, len(pvMeta))
	for _, nodeMeta := range pvMeta {
		isActive := isUnlocked && (raw.UpgradeID == nodeMeta.ID || (raw.UpgradeID > 0 && raw.UpgradeID >= nodeMeta.ID))
		pvNode := PotentialVisionNode{
			ID:          nodeMeta.ID,
			Level:       nodeMeta.Level,
			LevelName:   m.store.Localize(nodeMeta.LevelNameKey, string(m.lang)),
			Title:       m.store.Localize(nodeMeta.TitleKey, string(m.lang)),
			Description: m.store.Localize(nodeMeta.DescKey, string(m.lang)),
			IsActive:    isActive,
		}
		pvNode.FormattedHTML = pvNode.FormatHTML()
		pvNodes = append(pvNodes, pvNode)
	}

	return &PotentialVision{
		IsUnlocked: isUnlocked,
		CurrentID:  raw.UpgradeID,
		Nodes:      pvNodes,
	}
}

// mapWEngine converts raw weapon data into a WEngine domain object.
// `PassiveDescKeys` from WeaponMeta contains a slice of description keys
// corresponding to the weapon's phase/refinement level (0-4). We use the (1-indexed)
// Modification level - 1 to look up the correct description text.
func (m *profileMapper) mapWEngine(raw *zzz.Weapon) *WEngine {
	if raw == nil {
		return nil
	}

	meta, ok := m.store.WeaponMeta(raw.ID)
	if !ok {
		return nil
	}

	wPhase := raw.UpgradeLevel - 1
	if wPhase < 0 {
		wPhase = 0
	}

	w := &WEngine{
		ID:            raw.ID,
		UID:           strconv.Itoa(raw.UID),
		Level:         raw.Level,
		Phase:         raw.BreakLevel,
		Modification:  raw.UpgradeLevel,
		Name:          m.store.Localize(meta.ItemName, string(m.lang)),
		Rarity:        mapRarity(meta.Rarity),
		Specialty:     Specialty(meta.ProfessionType),
		SpecialtyName: m.store.Localize(mapSpecialtyLocKey(meta.ProfessionType), string(m.lang)),
		IconURL:       buildEnkaURL(meta.ImagePath),
		MainStat:      m.mapStat(meta.MainStat.PropertyID, calcWEngineMainStat(m.store, meta, raw.Level, raw.BreakLevel), 0),
		SecondaryStat: m.mapStat(meta.SecondaryStat.PropertyID, calcWEngineSecondaryStat(m.store, meta, raw.BreakLevel), 0),
	}

	if wPhase < len(meta.PassiveDescKeys) {
		w.PassiveDescription = m.store.Localize(meta.PassiveDescKeys[wPhase], string(m.lang))
		w.FormattedHTML = w.FormatHTML()
	}

	return w
}

// mapDriveDisc converts raw equipment data into a DriveDisc domain object.
// The main stat scaling works differently here. The raw API provides
// only the base value of the main stat at Level 0. We must look up the correct
// level modifier from the EquipmentLevelTemplate and apply it (LevelMod / 10000)
// to calculate the actual main stat value at the current disc level.
func (m *profileMapper) mapDriveDisc(raw *zzz.Equipment, slot int) *DriveDisc {
	d := &DriveDisc{
		ID:    raw.ID,
		UID:   strconv.Itoa(raw.UID),
		Slot:  slot,
		Level: raw.Level,
	}

	if meta, ok := m.store.EquipmentMeta(raw.ID); ok {
		d.Set = Set{ID: SetID(meta.SuitID)}
		d.Rarity = mapRarity(meta.Rarity)
		if suitMeta, ok := m.store.EquipmentSuitMeta(meta.SuitID); ok {
			d.Set.Name = m.store.Localize(suitMeta.Name, string(m.lang))
			d.IconPath = buildEnkaURL(suitMeta.Icon)
		}
	}

	if len(raw.MainPropertyList) > 0 {
		prop := raw.MainPropertyList[0]

		levelMod := 0
		if meta, ok := m.store.EquipmentMeta(raw.ID); ok {
			if lvlTpl, ok := m.store.EquipmentLevelTemplate(meta.Rarity, raw.Level); ok {
				levelMod = lvlTpl.MainStat
			}
		}

		scaledVal := float64(prop.PropertyValue) * (1.0 + float64(levelMod)/10000.0)
		d.MainStat = m.mapStat(prop.PropertyID, int(scaledVal), 0)
	}

	d.SubStats = make([]StatValue, 0, len(raw.RandomPropertyList))
	for _, prop := range raw.RandomPropertyList {
		rolls := prop.PropertyLevel
		if rolls == 0 {
			rolls = 1
		}
		d.SubStats = append(d.SubStats, m.mapStat(prop.PropertyID, prop.PropertyValue*rolls, rolls))
	}

	return d
}

// mapStat creates a StatValue from a property ID, raw value, and roll count.
// It detects whether a stat is a percentage by inspecting the `Format` string
// in the PropertyMeta (e.g., "{0:0.#}%"). If it is a percentage, the raw integer
// value is divided by 10000.0, as per the game's internal representation convention.
func (m *profileMapper) mapStat(propID int, rawValue int, rolls int) StatValue {
	pid := PropertyID(propID)
	sv := StatValue{
		PropertyID: pid,
		Rolls:      rolls,
		Value:      float64(rawValue),
		IconURL:    pid.IconURL(),
	}

	meta, ok := m.store.PropertyMeta(propID)
	if ok {
		sv.Name = m.store.Localize(meta.Name, string(m.lang))
		sv.IsPercent = strings.Contains(meta.Format, "%")
		if sv.IsPercent {
			sv.Value = float64(rawValue) / 10000.0
		}
	} else {
		sv.Name = fmt.Sprintf("Stat_%d", propID)
	}

	return sv
}

// detectSetBonuses returns the active set bonuses from equipped drive discs.
// This reports the highest achieved set bonus (2pc or 4pc) in the UI text,
// but both 2pc and 4pc property bonuses are accumulated behind the scenes.
func (m *profileMapper) detectSetBonuses(discs []DriveDisc) []DriveDiscSetBonus {
	counts := make(map[SetID]int)
	names := make(map[SetID]string)

	for _, d := range discs {
		if d.Set.ID > 0 {
			counts[d.Set.ID]++
			names[d.Set.ID] = d.Set.Name
		}
	}

	var bonuses []DriveDiscSetBonus
	for setID, count := range counts {
		if count < 2 {
			continue
		}

		var setMeta store.EquipmentSuitMeta
		if meta, ok := m.store.EquipmentSuitMeta(int(setID)); ok {
			setMeta = meta
		}

		var effects []SetEffect
		if setMeta.Set2DescKey != "" {
			desc := m.store.Localize(setMeta.Set2DescKey, string(m.lang))
			effects = append(effects, SetEffect{
				PieceCount:    2,
				Description:   desc,
				FormattedHTML: formatHTML(desc),
				IsActive:      count >= 2,
			})
		}
		if setMeta.Set4DescKey != "" {
			desc := m.store.Localize(setMeta.Set4DescKey, string(m.lang))
			effects = append(effects, SetEffect{
				PieceCount:    4,
				Description:   desc,
				FormattedHTML: formatHTML(desc),
				IsActive:      count >= 4,
			})
		}

		bonuses = append(bonuses, DriveDiscSetBonus{
			Set:     Set{ID: setID, Name: names[setID]},
			Count:   count,
			Effects: effects,
		})
	}

	return bonuses
}

// mapSpecialtyLocKey maps the raw profession type string to the locs.json key.
func mapSpecialtyLocKey(raw string) string {
	switch raw {
	case "Attack":
		return "ProfessionName_PowerfulAttack"
	case "Stun":
		return "ProfessionName_BreakStun"
	case "Anomaly":
		return "ProfessionName_ElementAbnormal"
	case "Support":
		return "ProfessionName_Support"
	case "Defense":
		return "ProfessionName_Defence"
	case "Rupture":
		return "ProfessionName_Rupture"
	case "Armorer":
		return "ProfessionName_Armorer"
	default:
		return "ProfessionName_" + raw
	}
}

// mapRawToAttribute maps the internal element type string to the domain Attribute enum.
func mapRawToAttribute(raw string) Attribute {
	switch raw {
	case "Physics":
		return AttributePhysical
	case "Elec":
		return AttributeElectric
	case "Fire":
		return AttributeFire
	case "GenesisFlare":
		return AttributeGenesisFlare
	case "Ice":
		return AttributeIce
	case "Ether":
		return AttributeEther
	case "Wind":
		return AttributeWind
	case "FireFrost":
		return AttributeFrost
	case "ZhenZhenAssault":
		return AttributeHonedEdge
	case "AuricEther":
		return AttributeAuricInk
	case "Lumen":
		return AttributeLumiflux
	default:
		return Attribute(raw)
	}
}

// mapRarity maps the internal integer rarity tier to the string enum.
func mapRarity(raw int) Rarity {
	switch raw {
	case 4:
		return RarityS
	case 3:
		return RarityA
	case 2:
		return RarityB
	default:
		return Rarity("Unknown")
	}
}

// mapRegion maps the raw region string from EnkaNetwork to the domain Region enum.
func mapRegion(raw string) Region {
	rawLower := strings.ToLower(raw)
	switch rawLower {
	case "eu", "europe", "prod_gf_eu":
		return RegionEU
	case "na", "america", "usa", "prod_gf_us":
		return RegionNA
	case "asia", "prod_gf_jp":
		return RegionAsia
	case "twhkmo", "tw", "hk", "mo", "prod_gf_sg":
		return RegionTWHKMO
	default:
		// Fallback
		return Region(raw)
	}
}

// buildEnkaURL constructs a full URL to the Enka.network ZZZ image asset.
func buildEnkaURL(path string) string {
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "http") {
		return path
	}
	path = strings.TrimPrefix(path, "/")
	path = strings.TrimPrefix(path, "ui/zzz/")
	path = strings.TrimPrefix(path, "ui/")
	if !strings.HasSuffix(path, ".png") && !strings.HasSuffix(path, ".jpg") && !strings.HasSuffix(path, ".webp") {
		path += ".png"
	}
	return EnkaAssetBaseURL + path
}

func detectSkillType(nameKey string) SkillType {
	switch {
	case strings.Contains(nameKey, "UniqueSkill") || strings.Contains(nameKey, "MathSkill"):
		return SkillTypePassive
	case strings.Contains(nameKey, "_Special_") || strings.Contains(nameKey, "_ExSpecial_") || strings.Contains(nameKey, "_CoAttack_") || strings.Contains(nameKey, "_EnhanceCoAttack_"):
		return SkillTypeSpecial
	case strings.Contains(nameKey, "_Evade_") || strings.Contains(nameKey, "_Dash_") || strings.Contains(nameKey, "_Rush_") || strings.Contains(nameKey, "_Counter_"):
		return SkillTypeDodge
	case strings.Contains(nameKey, "_QTE_") || strings.Contains(nameKey, "_ExQTE_") || strings.Contains(nameKey, "_FinishingSlash_"):
		return SkillTypeChain
	case strings.Contains(nameKey, "Aid") || strings.Contains(nameKey, "_CounterAssist_") || strings.Contains(nameKey, "_Appear_"):
		return SkillTypeAssist
	default:
		return SkillTypeBasic
	}
}

func (m *profileMapper) getSkillTypeName(st SkillType) string {
	switch st {
	case SkillTypeBasic:
		return m.store.Localize("SkillCategory_Basic", string(m.lang))
	case SkillTypeDodge:
		return m.store.Localize("SkillCategory_Dodge", string(m.lang))
	case SkillTypeAssist:
		return m.store.Localize("SkillCategory_Assist", string(m.lang))
	case SkillTypeSpecial:
		return m.store.Localize("SkillCategory_Special", string(m.lang))
	case SkillTypeChain:
		return m.store.Localize("SkillCategory_Chain", string(m.lang))
	case SkillTypePassive:
		return m.store.Localize("SkillCategory_Passive", string(m.lang))
	default:
		return string(st)
	}
}

var skillPropRegex = regexp.MustCompile(`\{Skill:(\d+),\s*Prop:(\d+)\}`)

func (m *profileMapper) evaluateSkillParamFormula(formula string, level int) string {
	if formula == "" {
		return ""
	}

	if strings.Contains(formula, "SpCost") || strings.Contains(formula, "SpConsume") || strings.Contains(formula, "SpCostValue") {
		switch m.lang {
		case LangRU:
			return "40 ед."
		default:
			return "40 pts."
		}
	}

	matches := skillPropRegex.FindAllStringSubmatch(formula, -1)
	if len(matches) == 0 {
		return ""
	}

	evalSingle := func(skIDStr, propIDStr string) float64 {
		skID, err := strconv.Atoi(skIDStr)
		if err != nil {
			return 0
		}
		propID, err := strconv.Atoi(propIDStr)
		if err != nil {
			return 0
		}

		tpl, ok := m.store.SkillTemplateMeta(skID)
		if !ok {
			return 0
		}

		baseLvl := level
		if baseLvl < 1 {
			baseLvl = 1
		}

		switch propID {
		case 1001: // Damage ratio
			bd := float64(tpl.BaseDmg) / 100.0
			gd := float64(tpl.GrowDmg) / 100.0
			return bd + gd*float64(baseLvl-1)
		case 1002: // Stun / Daze ratio
			bs := float64(tpl.BaseStun) / 100.0
			gs := float64(tpl.GrowStun) / 100.0
			return bs + gs*float64(baseLvl-1)
		case 1003, 1004, 1005:
			return float64(tpl.ExtraDmg) / 100.0
		default:
			return 0
		}
	}

	if strings.Contains(formula, "+") && len(matches) == 2 {
		v1 := evalSingle(matches[0][1], matches[0][2])
		v2 := evalSingle(matches[1][1], matches[1][2])
		return fmt.Sprintf("%.1f%% + %.1f%%", v1, v2)
	}

	v := evalSingle(matches[0][1], matches[0][2])
	if v == 0 {
		return ""
	}
	return fmt.Sprintf("%.1f%%", v)
}
