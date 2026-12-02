package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const rawRootKey = "LKBLDNAAJBB"

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func readJSON(path string, v interface{}) {
	b, err := os.ReadFile(path)
	check(err)
	err = json.Unmarshal(b, v)
	check(err)
}

func readFileCfg[T any](zenlessDir, name string) []T {
	var raw map[string][]T
	readJSON(filepath.Join(zenlessDir, "FileCfg", name), &raw)
	items, ok := raw[rawRootKey]
	if !ok {
		log.Fatalf("%s missing expected root key %s", name, rawRootKey)
	}
	return items
}

func readGzJSON(path string, v interface{}) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	gzReader, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return err
	}
	defer func() { _ = gzReader.Close() }()
	data, err := io.ReadAll(gzReader)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func writeJSON(path string, v interface{}, indent string) {
	b, err := json.MarshalIndent(v, "", indent)
	check(err)
	err = os.WriteFile(path, b, 0644)
	check(err)
}

func writeGzJSON(path string, v interface{}) {
	b, err := json.Marshal(v)
	check(err)
	var buf bytes.Buffer
	gzWriter, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	check(err)
	_, err = gzWriter.Write(b)
	check(err)
	err = gzWriter.Close()
	check(err)
	err = os.WriteFile(path, buf.Bytes(), 0644)
	check(err)
}

type rawPropPair struct {
	PropID int `json:"EFAEFNIBEKD"`
	Value  int `json:"ENHAGBINNFN"`
}

type rawPassivePropPair struct {
	PropID int `json:"LBDPCBPHJPL"`
	Value  int `json:"DAJGKGCBHHP"`
}

type rawItem struct {
	ID       int    `json:"HIEFBLJIGBM"`
	Name     string `json:"NGPODGLHJCJ"`
	Rarity   int    `json:"DJKHHFLNAPM"`
	IconPath string `json:"PIBOPPBCCEH"`
}

var professionIDToType = map[int]string{
	1: "Attack",
	2: "Stun",
	3: "Anomaly",
	4: "Support",
	5: "Defense",
	6: "Rupture",
	7: "Armorer",
}

var titleMaterialColors = map[string][2]string{
	"": {"ffffff", "ffffff"},
	"Assets/NapResources/UI/Materials/General/UI_Title_Brilliant.mat": {"fab700", "fe6300"},
	"Assets/NapResources/UI/Materials/General/UI_Title_Default.mat":   {"e6e9ea", "8ea3ae"},
	"Assets/NapResources/UI/Materials/General/UI_Title_Standard.mat":  {"00cefb", "0263e5"},
	"Assets/NapResources/UI/Materials/General/UI_Title_Trust.mat":     {"f58661", "fe357b"},
	"Assets/NapResources/UI/Materials/General/UI_Title_XBox.mat":      {"9bf00b", "107c10"},
}

var defaultAgentColors = map[int]map[string]string{
	1601: {"Accent": "#c0392b", "AccentExtra": "#f39c12", "Mindscape": "#f39c12"},
	1651: {"Accent": "#5b2c6f", "AccentExtra": "#a569bd", "Mindscape": "#a569bd"},
	1661: {"Accent": "#3b4cca", "AccentExtra": "#7fb3d5", "Mindscape": "#7fb3d5"},
}

func skillTabToType(tab int) string {
	switch tab {
	case 0:
		return "basic"
	case 1:
		return "special"
	case 2:
		return "dodge"
	case 3:
		return "chain"
	case 6:
		return "assist"
	default:
		return ""
	}
}

func main() {
	assetsDir := filepath.Join("internal", "assets", "data")
	zenlessDir := "zenlessdata"

	langFiles := map[string]string{
		"de":    "TextMap_DETemplateTb.json",
		"en":    "TextMap_ENTemplateTb.json",
		"es":    "TextMap_ESTemplateTb.json",
		"fr":    "TextMap_FRTemplateTb.json",
		"id":    "TextMap_IDTemplateTb.json",
		"ja":    "TextMap_JATemplateTb.json",
		"ko":    "TextMap_KOTemplateTb.json",
		"pt":    "TextMap_PTTemplateTb.json",
		"ru":    "TextMap_RUTemplateTb.json",
		"th":    "TextMap_THTemplateTb.json",
		"vi":    "TextMap_VITemplateTb.json",
		"zh-cn": "TextMapTemplateTb.json",
		"zh-tw": "TextMap_CHTTemplateTb.json",
	}

	overwriteFiles := map[string]string{
		"de":    "TextMap_DEOverwriteTemplateTb.json",
		"en":    "TextMap_ENOverwriteTemplateTb.json",
		"es":    "TextMap_ESOverwriteTemplateTb.json",
		"fr":    "TextMap_FROverwriteTemplateTb.json",
		"id":    "TextMap_IDOverwriteTemplateTb.json",
		"ja":    "TextMap_JAOverwriteTemplateTb.json",
		"ko":    "TextMap_KOOverwriteTemplateTb.json",
		"pt":    "TextMap_PTOverwriteTemplateTb.json",
		"ru":    "TextMap_RUOverwriteTemplateTb.json",
		"th":    "TextMap_THOverwriteTemplateTb.json",
		"vi":    "TextMap_VIOverwriteTemplateTb.json",
		"zh-cn": "TextMapOverwriteTemplateTb.json",
		"zh-tw": "TextMap_CHTOverwriteTemplateTb.json",
	}

	locsDir := filepath.Join(assetsDir, "locs")
	_ = os.MkdirAll(locsDir, 0755)

	locs := make(map[string]map[string]string)
	for lang := range langFiles {
		var langDict map[string]string
		gzPath := filepath.Join(locsDir, lang+".json.gz")
		if err := readGzJSON(gzPath, &langDict); err == nil && langDict != nil {
			locs[lang] = langDict
		} else {
			locs[lang] = make(map[string]string)
		}
	}

	textMaps := make(map[string]map[string]string)
	for lang, filename := range langFiles {
		var tm map[string]string
		readJSON(filepath.Join(zenlessDir, "TextMap", filename), &tm)
		if owFile, ok := overwriteFiles[lang]; ok {
			owPath := filepath.Join(zenlessDir, "TextMap", owFile)
			if _, err := os.Stat(owPath); err == nil {
				var ow map[string]string
				readJSON(owPath, &ow)
				for k, v := range ow {
					tm[k] = v
				}
			}
		}
		textMaps[lang] = tm
	}

	keysToExtract := make(map[string]bool)

	itemsByID := make(map[int]rawItem)
	for _, it := range readFileCfg[rawItem](zenlessDir, "ItemTemplateTb.json") {
		itemsByID[it.ID] = it
	}

	// Elements
	type rawDamageElement struct {
		ElementID   int    `json:"IBGHDAJOMNF"`
		NameKey     string `json:"NGPODGLHJCJ"`
		VariantCode int    `json:"DIEGAHBPCBL"`
	}
	type elemKey struct {
		ElementID   int
		VariantCode int
	}
	elementMap := make(map[elemKey]string)
	for _, el := range readFileCfg[rawDamageElement](zenlessDir, "DamageElementConfigTemplateTb.json") {
		if el.NameKey != "" {
			keysToExtract[el.NameKey] = true
			if el.ElementID != 0 {
				elementMap[elemKey{ElementID: el.ElementID, VariantCode: el.VariantCode}] = strings.TrimPrefix(el.NameKey, "ElementType_")
			}
		}
	}

	// Professions
	type rawProfession struct {
		NameKey string `json:"AJLFMCBIPJC"`
		DescKey string `json:"JFCJEIJCAKO"`
	}
	for _, item := range readFileCfg[rawProfession](zenlessDir, "AvatarProfessionTemplateTb.json") {
		if item.NameKey != "" {
			keysToExtract[item.NameKey] = true
		}
		if item.DescKey != "" {
			keysToExtract[item.DescKey] = true
		}
	}

	// Weapons
	type rawWeapon struct {
		ID            int         `json:"ONMFNOKEPCO"`
		AvatarID      int         `json:"DIOFGENONAE"`
		ProfessionID  int         `json:"NICBFOOMJCK"`
		MainStat      rawPropPair `json:"ODJIIJKFJGL"`
		SecondaryStat rawPropPair `json:"MHNDECJJEEL"`
	}
	type rawWeaponTalent struct {
		WeaponID int    `json:"HPKPECLBEPB"`
		Phase    int    `json:"DDLADILHDFN"`
		DescKey  string `json:"CCBCKKICGAH"`
	}
	wtMap := make(map[string][]string)
	weaponTalents := readFileCfg[rawWeaponTalent](zenlessDir, "WeaponTalentTemplateTb.json")
	sort.Slice(weaponTalents, func(i, j int) bool {
		if weaponTalents[i].WeaponID != weaponTalents[j].WeaponID {
			return weaponTalents[i].WeaponID < weaponTalents[j].WeaponID
		}
		return weaponTalents[i].Phase < weaponTalents[j].Phase
	})
	for _, wt := range weaponTalents {
		if wt.DescKey != "" {
			wid := strconv.Itoa(wt.WeaponID)
			wtMap[wid] = append(wtMap[wid], wt.DescKey)
		}
	}

	weapons := make(map[string]map[string]interface{})
	readJSON(filepath.Join(assetsDir, "weapons.json"), &weapons)
	avatarSignatureWeapon := make(map[int]int)
	for _, w := range readFileCfg[rawWeapon](zenlessDir, "WeaponTemplateTb.json") {
		if w.AvatarID > 0 {
			avatarSignatureWeapon[w.AvatarID] = w.ID
		}
		wid := strconv.Itoa(w.ID)
		it, ok := itemsByID[w.ID]
		if !ok {
			continue
		}
		keys := wtMap[wid]
		if len(keys) == 0 {
			for i := 1; i <= 5; i++ {
				keys = append(keys, fmt.Sprintf("Weapon_TalentDes_8%s0%d", wid, i))
			}
		}
		weapons[wid] = map[string]interface{}{
			"ItemName":       it.Name,
			"Rarity":         it.Rarity,
			"ProfessionType": professionIDToType[w.ProfessionID],
			"MainStat": map[string]int{
				"PropertyId":    w.MainStat.PropID,
				"PropertyValue": w.MainStat.Value,
			},
			"SecondaryStat": map[string]int{
				"PropertyId":    w.SecondaryStat.PropID,
				"PropertyValue": w.SecondaryStat.Value,
			},
			"ImagePath":       "/ui/zzz/" + filepath.Base(it.IconPath),
			"PassiveDescKeys": keys,
		}
	}
	for _, w := range weapons {
		if name, ok := w["ItemName"].(string); ok && name != "" {
			keysToExtract[name] = true
		}
		if keys, ok := w["PassiveDescKeys"].([]string); ok {
			for _, k := range keys {
				keysToExtract[k] = true
			}
		} else if keysRaw, ok := w["PassiveDescKeys"].([]interface{}); ok {
			for _, kr := range keysRaw {
				if k, ok := kr.(string); ok && k != "" {
					keysToExtract[k] = true
				}
			}
		}
	}
	writeJSON(filepath.Join(assetsDir, "weapons.json"), weapons, "  ")

	// Skins
	type rawSkin struct {
		ID       int      `json:"FEKFEAPNGCM"`
		AvatarID int      `json:"DIOFGENONAE"`
		NameKey  string   `json:"CACDALIIKAE"`
		DescKey  string   `json:"CPMGHBLGNEE"`
		Icon     string   `json:"FKCNFPCMKLN"`
		Tags     []string `json:"NPKNDOOJFHD"`
	}
	type skinEntry struct {
		Id        int    `json:"Id"`
		AvatarId  int    `json:"AvatarId"`
		NameKey   string `json:"NameKey"`
		DescKey   string `json:"DescKey"`
		Icon      string `json:"Icon"`
		IsDefault bool   `json:"IsDefault"`
	}
	skins := make(map[string]skinEntry)
	nonDefaultSkinsByAvatar := make(map[int][]skinEntry)
	for _, s := range readFileCfg[rawSkin](zenlessDir, "AvatarSkinBaseTemplateTb.json") {
		isDef := false
		for _, tag := range s.Tags {
			if tag == "DefaultSkin" {
				isDef = true
				break
			}
		}
		entry := skinEntry{
			Id:        s.ID,
			AvatarId:  s.AvatarID,
			NameKey:   s.NameKey,
			DescKey:   s.DescKey,
			Icon:      s.Icon,
			IsDefault: isDef,
		}
		skins[strconv.Itoa(s.ID)] = entry
		if !isDef {
			nonDefaultSkinsByAvatar[s.AvatarID] = append(nonDefaultSkinsByAvatar[s.AvatarID], entry)
		}
		if s.NameKey != "" {
			keysToExtract[s.NameKey] = true
		}
		if s.DescKey != "" {
			keysToExtract[s.DescKey] = true
		}
	}
	writeJSON(filepath.Join(assetsDir, "skins.json"), skins, "    ")

	// Mindscapes
	type rawTalent struct {
		AvatarID int    `json:"DIOFGENONAE"`
		Rank     int    `json:"FJGEKNDFEIB"`
		TitleKey string `json:"GLGOLPHBPLH"`
		DescKey  string `json:"BKCEPEIFJCN"`
	}
	type mindscapeEntry struct {
		Rank     int    `json:"Rank"`
		TitleKey string `json:"TitleKey"`
		DescKey  string `json:"DescKey"`
	}
	mindscapes := make(map[string][]mindscapeEntry)
	playableAvatarIDs := make(map[int]bool)
	for _, m := range readFileCfg[rawTalent](zenlessDir, "AvatarTalentTemplateTb.json") {
		playableAvatarIDs[m.AvatarID] = true
		avStr := strconv.Itoa(m.AvatarID)
		mindscapes[avStr] = append(mindscapes[avStr], mindscapeEntry{
			Rank:     m.Rank,
			TitleKey: m.TitleKey,
			DescKey:  m.DescKey,
		})
		if m.TitleKey != "" {
			keysToExtract[m.TitleKey] = true
		}
		if m.DescKey != "" {
			keysToExtract[m.DescKey] = true
		}
	}
	for avStr := range mindscapes {
		sort.Slice(mindscapes[avStr], func(i, j int) bool {
			return mindscapes[avStr][i].Rank < mindscapes[avStr][j].Rank
		})
	}
	writeJSON(filepath.Join(assetsDir, "mindscapes.json"), mindscapes, "    ")

	// Potential Visions
	type rawPotentialVision struct {
		ID           int    `json:"HIEFBLJIGBM"`
		AvatarID     int    `json:"DIOFGENONAE"`
		Level        int    `json:"EJNLFCAPBGN"`
		LevelNameKey string `json:"DJIMOEDOIII"`
		TitleKey     string `json:"EAFHAKGAGJH"`
		DescKey      string `json:"PJPLEAJJKHI"`
	}
	type potentialVisionEntry struct {
		ID           int    `json:"ID"`
		Level        int    `json:"Level"`
		LevelNameKey string `json:"LevelNameKey"`
		TitleKey     string `json:"TitleKey"`
		DescKey      string `json:"DescKey"`
	}
	potentialVisions := make(map[string][]potentialVisionEntry)
	for _, pv := range readFileCfg[rawPotentialVision](zenlessDir, "AvatarSpecialAwakenTemplateTb.json") {
		avStr := strconv.Itoa(pv.AvatarID)
		potentialVisions[avStr] = append(potentialVisions[avStr], potentialVisionEntry(pvToEntry(pv.ID, pv.Level, pv.LevelNameKey, pv.TitleKey, pv.DescKey)))
		if pv.LevelNameKey != "" {
			keysToExtract[pv.LevelNameKey] = true
		}
		if pv.TitleKey != "" {
			keysToExtract[pv.TitleKey] = true
		}
		if pv.DescKey != "" {
			keysToExtract[pv.DescKey] = true
		}
	}
	for avStr := range potentialVisions {
		sort.Slice(potentialVisions[avStr], func(i, j int) bool {
			return potentialVisions[avStr][i].Level < potentialVisions[avStr][j].Level
		})
	}
	writeJSON(filepath.Join(assetsDir, "potential_visions.json"), potentialVisions, "  ")

	// Avatars
	type rawAvatarBase struct {
		ID   int    `json:"HIEFBLJIGBM"`
		Name string `json:"NGPODGLHJCJ"`
	}
	type rawAvatarBattle struct {
		ID                 int   `json:"HIEFBLJIGBM"`
		HP                 int   `json:"PFCLMBAHEFA"`
		HPGrowth           int   `json:"HLIFFMOFLPB"`
		ATK                int   `json:"OCLDOMOIMGJ"`
		ATKGrowth          int   `json:"KGPDIHGOLFI"`
		DEF                int   `json:"MMDCKFOFMED"`
		DEFGrowth          int   `json:"JKCOBIMNHJK"`
		CritRate           int   `json:"CEILFMGPFHE"`
		CritDMG            int   `json:"GFFAEDNHFKD"`
		Impact             int   `json:"FDMHKKCGHNM"`
		AnomalyMastery     int   `json:"HKJONDAMDNL"`
		AnomalyProficiency int   `json:"JFCOLPOHOHK"`
		EnergyRegen        int   `json:"FJJAHANCMFH"`
		RpRecover          int   `json:"KEKGNIJHHEI"`
		ProfessionID       int   `json:"GOBFDKKBIAC"`
		Elements           []int `json:"OOPMGBIDEFL"`
		SpecialElement     int   `json:"HIKAEPPFGEG"`
		HighlightIndices   []int `json:"CMGFGMMHMJK"`
	}
	type rawAvatarAdv struct {
		AvatarID  int `json:"DIOFGENONAE"`
		PromLevel int `json:"LPFHIJMBEAB"`
		HP        int `json:"PFCLMBAHEFA"`
		ATK       int `json:"OCLDOMOIMGJ"`
		DEF       int `json:"MMDCKFOFMED"`
	}
	type rawAvatarPassive struct {
		AvatarID int                  `json:"DIOFGENONAE"`
		Level    int                  `json:"JMHJLNADJAP"`
		Props    []rawPassivePropPair `json:"FKDDFPLFMMH"`
	}
	type rawPropView struct {
		Index     int `json:"HIEFBLJIGBM"`
		PropGroup int `json:"LBDPCBPHJPL"`
	}

	avBaseByID := make(map[int]rawAvatarBase)
	for _, b := range readFileCfg[rawAvatarBase](zenlessDir, "AvatarBaseTemplateTb.json") {
		avBaseByID[b.ID] = b
	}
	avBattleByID := make(map[int]rawAvatarBattle)
	for _, b := range readFileCfg[rawAvatarBattle](zenlessDir, "AvatarBattleTemplateTb.json") {
		avBattleByID[b.ID] = b
	}
	avAdvByID := make(map[int][]rawAvatarAdv)
	for _, a := range readFileCfg[rawAvatarAdv](zenlessDir, "AvatarLevelAdvanceTemplateTb.json") {
		avAdvByID[a.AvatarID] = append(avAdvByID[a.AvatarID], a)
	}
	avPassiveByID := make(map[int][]rawAvatarPassive)
	for _, p := range readFileCfg[rawAvatarPassive](zenlessDir, "AvatarPassiveSkillTemplateTb.json") {
		avPassiveByID[p.AvatarID] = append(avPassiveByID[p.AvatarID], p)
	}
	propViewMap := map[int]int{19: 12301}
	for _, pv := range readFileCfg[rawPropView](zenlessDir, "AvatarPropertyViewTemplateTb.json") {
		propViewMap[pv.Index] = pv.PropGroup*100 + 1
	}

	var avatars map[string]map[string]interface{}
	readJSON(filepath.Join(assetsDir, "avatars.json"), &avatars)

	for aid := range playableAvatarIDs {
		avStr := strconv.Itoa(aid)
		b, okB := avBattleByID[aid]
		baseInfo, okBase := avBaseByID[aid]
		if !okB || !okBase {
			continue
		}

		profType := professionIDToType[b.ProfessionID]
		if existing, ok := avatars[avStr]; ok {
			if pt, ok := existing["ProfessionType"].(string); ok && pt != "" {
				profType = pt
			}
		}

		baseProps := map[string]int{
			"11101": b.HP,
			"12101": b.ATK,
			"13101": b.DEF,
			"12201": b.Impact,
			"20101": b.CritRate,
			"21101": b.CritDMG,
			"31401": b.AnomalyMastery,
			"31201": b.AnomalyProficiency,
			"30501": b.EnergyRegen,
			"32001": b.RpRecover,
		}
		if profType == "Armorer" {
			baseProps["32401"] = 0
		}

		growthProps := map[string]int{
			"11101": b.HPGrowth,
			"12101": b.ATKGrowth,
			"13101": b.DEFGrowth,
		}

		advs := avAdvByID[aid]
		sort.Slice(advs, func(i, j int) bool { return advs[i].PromLevel < advs[j].PromLevel })
		promProps := make([]map[string]int, 0, len(advs))
		for _, a := range advs {
			promProps = append(promProps, map[string]int{
				"11101": a.HP,
				"12101": a.ATK,
				"13101": a.DEF,
			})
		}

		passives := avPassiveByID[aid]
		sort.Slice(passives, func(i, j int) bool { return passives[i].Level < passives[j].Level })
		var coreProps []map[string]int
		if len(passives) > 0 {
			zeroMap := make(map[string]int, len(passives[0].Props))
			for _, pr := range passives[0].Props {
				zeroMap[strconv.Itoa(pr.PropID)] = 0
			}
			coreProps = append(coreProps, zeroMap)
			for _, ps := range passives {
				lvlMap := make(map[string]int, len(ps.Props))
				for _, pr := range ps.Props {
					lvlMap[strconv.Itoa(pr.PropID)] = pr.Value
				}
				coreProps = append(coreProps, lvlMap)
			}
		}

		avEntry, exists := avatars[avStr]
		if !exists {
			elemName := ""
			if len(b.Elements) > 0 {
				if name, ok := elementMap[elemKey{ElementID: b.Elements[0], VariantCode: b.SpecialElement}]; ok {
					elemName = name
				} else if name, ok := elementMap[elemKey{ElementID: b.Elements[0], VariantCode: 0}]; ok {
					elemName = name
				}
			}
			hlProps := make([]int, 0, len(b.HighlightIndices))
			for _, idx := range b.HighlightIndices {
				if pid, ok := propViewMap[idx]; ok {
					hlProps = append(hlProps, pid)
				}
			}
			avSkins := make(map[string]map[string]string)
			for _, sk := range nonDefaultSkinsByAvatar[aid] {
				circle := strings.Replace(sk.Icon, "IconRole", "IconRoleCircle", 1)
				avSkins[strconv.Itoa(sk.Id)] = map[string]string{
					"Image":      "/ui/zzz/" + sk.Icon + ".png",
					"CircleIcon": "/ui/zzz/" + circle + ".png",
				}
			}
			colors := defaultAgentColors[aid]
			if colors == nil {
				colors = map[string]string{"Accent": "#ffffff", "AccentExtra": "#ffffff", "Mindscape": "#ffffff"}
			}
			rarity := 4
			if it, ok := itemsByID[aid]; ok && it.Rarity > 0 {
				rarity = it.Rarity
			}
			avEntry = map[string]interface{}{
				"Name":           baseInfo.Name,
				"Rarity":         rarity,
				"ProfessionType": profType,
				"ElementTypes":   []string{elemName},
				"Image":          fmt.Sprintf("/ui/zzz/IconRole%d.png", aid),
				"CircleIcon":     fmt.Sprintf("/ui/zzz/IconRoleCircle%d.png", aid),
				"WeaponId":       avatarSignatureWeapon[aid],
				"Skins":          avSkins,
				"Colors":         colors,
				"HighlightProps": hlProps,
			}
			avatars[avStr] = avEntry
		}

		avEntry["BaseProps"] = baseProps
		avEntry["GrowthProps"] = growthProps
		avEntry["PromotionProps"] = promProps
		avEntry["CoreEnhancementProps"] = coreProps
	}

	for _, a := range avatars {
		if name, ok := a["Name"].(string); ok && name != "" {
			keysToExtract[name] = true
		}
	}
	writeJSON(filepath.Join(assetsDir, "avatars.json"), avatars, "    ")

	// Properties (preserve existing Enka-compatible Name/Format keys)
	var props map[string]map[string]interface{}
	readJSON(filepath.Join(assetsDir, "property.json"), &props)
	for _, p := range props {
		if name, ok := p["Name"].(string); ok && name != "" {
			keysToExtract[name] = true
		}
	}

	// Equipments (Items + Suits)
	type rawEquipItem struct {
		ID     int `json:"ONMFNOKEPCO"`
		SuitID int `json:"HFOCBJCIAOJ"`
	}
	type rawEquipSuit struct {
		ID            int           `json:"HIEFBLJIGBM"`
		Name          string        `json:"NGPODGLHJCJ"`
		Set2DescKey   string        `json:"LHJHBODBDAK"`
		Set4DescKey   string        `json:"ILKCDCLFMHB"`
		IconPath      string        `json:"FNEBOEEPNDM"`
		SetBonusProps []rawPropPair `json:"NMFAKHEIJAH"`
	}

	eqItemsOut := make(map[string]map[string]int)
	for _, eq := range readFileCfg[rawEquipItem](zenlessDir, "EquipmentTemplateTb.json") {
		rarity := 0
		if it, ok := itemsByID[eq.ID]; ok {
			rarity = it.Rarity
		}
		eqItemsOut[strconv.Itoa(eq.ID)] = map[string]int{
			"Rarity": rarity,
			"SuitId": eq.SuitID,
		}
	}

	eqSuitsOut := make(map[string]map[string]interface{})
	for _, s := range readFileCfg[rawEquipSuit](zenlessDir, "EquipmentSuitTemplateTb.json") {
		bonus := make(map[string]int, len(s.SetBonusProps))
		for _, p := range s.SetBonusProps {
			bonus[strconv.Itoa(p.PropID)] = p.Value
		}
		eqSuitsOut[strconv.Itoa(s.ID)] = map[string]interface{}{
			"Icon":          "/ui/zzz/" + filepath.Base(s.IconPath),
			"Name":          s.Name,
			"SetBonusProps": bonus,
			"Set2DescKey":   s.Set2DescKey,
			"Set4DescKey":   s.Set4DescKey,
		}
		if s.Name != "" {
			keysToExtract[s.Name] = true
		}
		if s.Set2DescKey != "" {
			keysToExtract[s.Set2DescKey] = true
		}
		if s.Set4DescKey != "" {
			keysToExtract[s.Set4DescKey] = true
		}
	}
	writeJSON(filepath.Join(assetsDir, "equipments.json"), map[string]interface{}{
		"Items": eqItemsOut,
		"Suits": eqSuitsOut,
	}, "  ")

	// Skills
	type SkillDesItem struct {
		AvatarID int    `json:"DIOFGENONAE"`
		SkillTab int    `json:"NPFPHLCMAGB"`
		Title    string `json:"IECGFPDGOBG"`
		Desc     string `json:"MBDIGPKGCAE"`
		Formula  string `json:"ENHAGBINNFN"`
	}
	type PassiveSkillDesItem struct {
		AvatarID int      `json:"DIOFGENONAE"`
		Titles   []string `json:"BDDNGFGGBME"`
		Descs    []string `json:"LCLNKCBLCBA"`
	}
	type SkillParamMeta struct {
		NameKey string `json:"NameKey"`
		Formula string `json:"Formula"`
	}
	type SkillMeta struct {
		Type    string           `json:"Type,omitempty"`
		NameKey string           `json:"NameKey"`
		DescKey string           `json:"DescKey"`
		Params  []SkillParamMeta `json:"Params,omitempty"`
	}

	skillsOutput := make(map[string][]SkillMeta)
	seenKeys := make(map[string]map[string]bool)
	currentSkillIdxMap := make(map[string]int)

	for _, item := range readFileCfg[SkillDesItem](zenlessDir, "AvatarSkillDesTemplateTb.json") {
		avStr := strconv.Itoa(item.AvatarID)
		if seenKeys[avStr] == nil {
			seenKeys[avStr] = make(map[string]bool)
		}

		if item.Title != "" {
			if seenKeys[avStr][item.Title] {
				continue
			}
			seenKeys[avStr][item.Title] = true

			skillsOutput[avStr] = append(skillsOutput[avStr], SkillMeta{
				Type:    skillTabToType(item.SkillTab),
				NameKey: item.Title,
				DescKey: item.Desc,
				Params:  make([]SkillParamMeta, 0),
			})
			currentSkillIdxMap[avStr] = len(skillsOutput[avStr]) - 1
			keysToExtract[item.Title] = true
			if item.Desc != "" {
				keysToExtract[item.Desc] = true
			}
		} else if item.Desc != "" && len(skillsOutput[avStr]) > 0 {
			matchingIdx := -1
			for idx, sk := range skillsOutput[avStr] {
				if sk.NameKey == item.Desc {
					matchingIdx = idx
					break
				}
			}
			if matchingIdx != -1 {
				currentSkillIdxMap[avStr] = matchingIdx
			} else if item.Formula != "" {
				cIdx := currentSkillIdxMap[avStr]
				skillsOutput[avStr][cIdx].Params = append(skillsOutput[avStr][cIdx].Params, SkillParamMeta{
					NameKey: item.Desc,
					Formula: item.Formula,
				})
				keysToExtract[item.Desc] = true
			}
		}
	}

	for _, item := range readFileCfg[PassiveSkillDesItem](zenlessDir, "AvatarPassiveSkillDesTemplateTb.json") {
		avStr := strconv.Itoa(item.AvatarID)
		if seenKeys[avStr] == nil {
			seenKeys[avStr] = make(map[string]bool)
		}
		for i := 0; i < len(item.Titles) && i < len(item.Descs); i++ {
			if item.Titles[i] == "" || seenKeys[avStr][item.Titles[i]] {
				continue
			}
			seenKeys[avStr][item.Titles[i]] = true

			skillsOutput[avStr] = append(skillsOutput[avStr], SkillMeta{
				Type:    "passive",
				NameKey: item.Titles[i],
				DescKey: item.Descs[i],
			})
			keysToExtract[item.Titles[i]] = true
			if item.Descs[i] != "" {
				keysToExtract[item.Descs[i]] = true
			}
		}
	}
	writeJSON(filepath.Join(assetsDir, "skills.json"), skillsOutput, "  ")

	// Skill templates
	type SkillTemplateRaw struct {
		ID       int `json:"HIEFBLJIGBM"`
		BaseDmg  int `json:"LLEGMNDFFAH"`
		GrowDmg  int `json:"NIDKEPFKJKO"`
		BaseStun int `json:"OECGMHOGMEF"`
		GrowStun int `json:"PHLLIAFNPJP"`
		ExtraDmg int `json:"HJGLJAIFNBK"`
		Cost     int `json:"ICNOMIIJBEM"`
	}
	type SkillTemplateMeta struct {
		BaseDmg  int `json:"bd"`
		GrowDmg  int `json:"gd"`
		BaseStun int `json:"bs"`
		GrowStun int `json:"gs"`
		ExtraDmg int `json:"ex"`
		Cost     int `json:"ec"`
	}
	skillTemplatesOutput := make(map[string]SkillTemplateMeta)
	for _, item := range readFileCfg[SkillTemplateRaw](zenlessDir, "AvatarSkillTemplateTb.json") {
		if item.ID == 0 {
			continue
		}
		skillTemplatesOutput[strconv.Itoa(item.ID)] = SkillTemplateMeta{
			BaseDmg:  item.BaseDmg,
			GrowDmg:  item.GrowDmg,
			BaseStun: item.BaseStun,
			GrowStun: item.GrowStun,
			ExtraDmg: item.ExtraDmg,
			Cost:     item.Cost,
		}
	}
	writeJSON(filepath.Join(assetsDir, "skill_templates.json"), skillTemplatesOutput, "  ")

	// Weapon and Equipment scaling templates
	type rawWeaponLevelItem struct {
		Rarity             int `json:"DJKHHFLNAPM"`
		Level              int `json:"DKAPIDHMENN"`
		MainStat           int `json:"JEPKKFHMDLJ"`
		SubStatDenominator int `json:"IHCHHMBFOJM"`
	}
	type cleanWeaponLevel struct {
		Rarity             int `json:"rarity"`
		Level              int `json:"level"`
		MainStat           int `json:"main_stat"`
		SubStatDenominator int `json:"sub_stat_denominator"`
	}
	var cleanWeaponLevels struct {
		List []cleanWeaponLevel `json:"list"`
	}
	for _, it := range readFileCfg[rawWeaponLevelItem](zenlessDir, "WeaponLevelTemplateTb.json") {
		cleanWeaponLevels.List = append(cleanWeaponLevels.List, cleanWeaponLevel(it))
	}
	writeJSON(filepath.Join(assetsDir, "WeaponLevelTemplateTb.json"), cleanWeaponLevels, "  ")

	type rawWeaponStarItem struct {
		Rarity     int `json:"DJKHHFLNAPM"`
		BreakLevel int `json:"EHJJBAKIGJC"`
		MainStat   int `json:"DHNILHEPPFN"`
		SubStat    int `json:"CNEIMCDGJOJ"`
	}
	type cleanWeaponStar struct {
		Rarity     int `json:"rarity"`
		BreakLevel int `json:"break_level"`
		MainStat   int `json:"main_stat"`
		SubStat    int `json:"sub_stat"`
	}
	var cleanWeaponStars struct {
		List []cleanWeaponStar `json:"list"`
	}
	for _, it := range readFileCfg[rawWeaponStarItem](zenlessDir, "WeaponStarTemplateTb.json") {
		cleanWeaponStars.List = append(cleanWeaponStars.List, cleanWeaponStar(it))
	}
	writeJSON(filepath.Join(assetsDir, "WeaponStarTemplateTb.json"), cleanWeaponStars, "  ")

	type rawEquipLevelItem struct {
		Rarity   int `json:"DJKHHFLNAPM"`
		Level    int `json:"DKAPIDHMENN"`
		MainStat int `json:"JEPKKFHMDLJ"`
	}
	type cleanEquipLevel struct {
		Rarity   int `json:"rarity"`
		Level    int `json:"level"`
		MainStat int `json:"main_stat"`
	}
	var cleanEquipLevels struct {
		List []cleanEquipLevel `json:"list"`
	}
	for _, it := range readFileCfg[rawEquipLevelItem](zenlessDir, "EquipmentLevelTemplateTb.json") {
		cleanEquipLevels.List = append(cleanEquipLevels.List, cleanEquipLevel(it))
	}
	writeJSON(filepath.Join(assetsDir, "EquipmentLevelTemplateTb.json"), cleanEquipLevels, "  ")

	// Namecards
	type rawCallingCard struct {
		ID   int    `json:"FJGDLHLIBOA"`
		Path string `json:"FPJPHILMNGP"`
	}
	namecards := make(map[string]map[string]string)
	for _, nc := range readFileCfg[rawCallingCard](zenlessDir, "CallingCardConfigTemplateTb.json") {
		namecards[strconv.Itoa(nc.ID)] = map[string]string{
			"Icon": "/ui/zzz/" + filepath.Base(nc.Path),
		}
	}
	writeJSON(filepath.Join(assetsDir, "namecards.json"), namecards, "    ")

	// PFPs
	type rawProfileCfg struct {
		ID   int    `json:"FBKBHJICHOP"`
		Path string `json:"KOGPAGLMOMB"`
	}
	pfps := make(map[string]map[string]string)
	for _, p := range readFileCfg[rawProfileCfg](zenlessDir, "ProfileConfigTemplateTb.json") {
		pfps[strconv.Itoa(p.ID)] = map[string]string{
			"Icon": "/ui/zzz/" + filepath.Base(p.Path),
		}
	}
	writeJSON(filepath.Join(assetsDir, "pfps.json"), pfps, "    ")

	// Medals (merge-only to preserve Enka-normalized PrefixIcon values on existing entries)
	type rawMedal struct {
		ID         int    `json:"JPOIEEOGILP"`
		Name       string `json:"PHEOCJCENPI"`
		Icon       string `json:"NJLKIIKPAJN"`
		TipNum     string `json:"JIGABIFALMK"`
		PrefixIcon string `json:"HIOKDOKOOPJ"`
	}
	medals := make(map[string]map[string]interface{})
	readJSON(filepath.Join(assetsDir, "medals.json"), &medals)
	for _, m := range readFileCfg[rawMedal](zenlessDir, "MedalConfigTemplateTb.json") {
		mid := strconv.Itoa(m.ID)
		if _, exists := medals[mid]; !exists {
			medals[mid] = map[string]interface{}{
				"Name":       m.Name,
				"Icon":       "/ui/zzz/" + filepath.Base(m.Icon),
				"TipNum":     m.TipNum,
				"PrefixIcon": m.PrefixIcon,
			}
		}
	}
	for _, m := range medals {
		if name, ok := m["Name"].(string); ok && name != "" {
			keysToExtract[name] = true
		}
		if tip, ok := m["TipNum"].(string); ok && tip != "" {
			keysToExtract[tip] = true
		}
	}
	writeJSON(filepath.Join(assetsDir, "medals.json"), medals, "    ")

	// Titles & Variants
	type rawTitle struct {
		ID       int    `json:"PJCAMCPGAJJ"`
		Text     string `json:"KPPBDOEDEKF"`
		Material string `json:"LPLJAPOMHPG"`
	}
	type rawTitleVariant struct {
		ID   int    `json:"BAPJAONEPBP"`
		Text string `json:"KPPBDOEDEKF"`
	}
	titlesOut := make(map[string]map[string]string)
	for _, t := range readFileCfg[rawTitle](zenlessDir, "TitleConfigTemplateTb.json") {
		cols, ok := titleMaterialColors[t.Material]
		if !ok {
			cols = [2]string{"ffffff", "ffffff"}
		}
		titlesOut[strconv.Itoa(t.ID)] = map[string]string{
			"TitleText": t.Text,
			"ColorA":    cols[0],
			"ColorB":    cols[1],
		}
		if t.Text != "" {
			keysToExtract[t.Text] = true
		}
	}
	titleVariantsOut := make(map[string]map[string]string)
	for _, tv := range readFileCfg[rawTitleVariant](zenlessDir, "VariableTitleGroupTemplateTb.json") {
		titleVariantsOut[strconv.Itoa(tv.ID)] = map[string]string{
			"TitleText": tv.Text,
		}
		if tv.Text != "" {
			keysToExtract[tv.Text] = true
		}
	}
	writeJSON(filepath.Join(assetsDir, "titles.json"), map[string]interface{}{
		"Titles":        titlesOut,
		"TitleVariants": titleVariantsOut,
	}, "    ")

	// Update Locs
	addedStats := make(map[string]int)
	for lang := range langFiles {
		if locs[lang] == nil {
			locs[lang] = make(map[string]string)
		}
	}

	for k := range keysToExtract {
		for lang, tm := range textMaps {
			if val, ok := tm[k]; ok {
				locs[lang][k] = val
				addedStats[lang]++
			}
		}
	}

	for lang, mapping := range locs {
		writeGzJSON(filepath.Join(locsDir, lang+".json.gz"), mapping)
	}
	fmt.Printf("Extraction complete. Processed %d keys across %d languages.\n", len(keysToExtract), len(langFiles))
	for lang, count := range addedStats {
		fmt.Printf("  - %s: %d strings\n", lang, count)
	}
}

func pvToEntry(id, level int, levelNameKey, titleKey, descKey string) struct {
	ID           int    `json:"ID"`
	Level        int    `json:"Level"`
	LevelNameKey string `json:"LevelNameKey"`
	TitleKey     string `json:"TitleKey"`
	DescKey      string `json:"DescKey"`
} {
	return struct {
		ID           int    `json:"ID"`
		Level        int    `json:"Level"`
		LevelNameKey string `json:"LevelNameKey"`
		TitleKey     string `json:"TitleKey"`
		DescKey      string `json:"DescKey"`
	}{
		ID:           id,
		Level:        level,
		LevelNameKey: levelNameKey,
		TitleKey:     titleKey,
		DescKey:      descKey,
	}
}
