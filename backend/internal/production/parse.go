package production

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type BibleCharacter struct {
	Name        string   `json:"name"`
	Aliases     []string `json:"aliases"`
	Role        string   `json:"role"`
	Gender      string   `json:"gender"`
	Age         string   `json:"age"`
	Description string   `json:"description"`
	Appearance  string   `json:"appearance"`
	Voice       string   `json:"voice"`
	// Looks 是角色在不同时期、身份或场合明显不同的其他造型（Appearance 是第一次登场时的造型）。
	Looks BibleLooks `json:"looks"`
}

// BibleLook 是角色的一套造型：FromChapter / ToChapter 是默认适用的原著章节序号（从 1 起，0 表示不限）。
type BibleLook struct {
	Name        string  `json:"name"`
	Appearance  string  `json:"appearance"`
	FromChapter FlexInt `json:"fromChapter"`
	ToChapter   FlexInt `json:"toChapter"`
}

// MaxCharacterLooks 是每个角色最多的造型数（不含角色本身的基础造型）。
const MaxCharacterLooks = 6

// BibleLooks 容忍模型把造型写成非数组或夹杂错误条目：读不懂的部分直接忽略，不让整份作品圣经解析失败。
type BibleLooks []BibleLook

func (l *BibleLooks) UnmarshalJSON(data []byte) error {
	var items []json.RawMessage
	if json.Unmarshal(data, &items) != nil {
		*l = nil
		return nil
	}
	looks := make(BibleLooks, 0, len(items))
	for _, item := range items {
		var look BibleLook
		if json.Unmarshal(item, &look) == nil {
			looks = append(looks, look)
		}
	}
	*l = looks
	return nil
}

// FlexInt 接受数字或数字字符串（模型常把章节序号写成 "21"），其他写法按 0 处理。
type FlexInt int

func (n *FlexInt) UnmarshalJSON(data []byte) error {
	var number float64
	if json.Unmarshal(data, &number) == nil {
		*n = FlexInt(number)
		return nil
	}
	var text string
	if json.Unmarshal(data, &text) == nil {
		if value, err := strconv.Atoi(strings.TrimSpace(text)); err == nil {
			*n = FlexInt(value)
			return nil
		}
	}
	*n = 0
	return nil
}

// LookChoices 是镜头里出镜角色选用的造型：键为角色名（或别名），值为造型名。
// 模型也可能写成 [{"name":"角色","look":"造型"}]，两种写法都接受；读不懂时为空，按本集默认造型。
type LookChoices map[string]string

func (l *LookChoices) UnmarshalJSON(data []byte) error {
	choices := LookChoices{}
	var object map[string]any
	if json.Unmarshal(data, &object) == nil {
		for key, value := range object {
			if text, ok := value.(string); ok && strings.TrimSpace(key) != "" && strings.TrimSpace(text) != "" {
				choices[strings.TrimSpace(key)] = strings.TrimSpace(text)
			}
		}
		*l = choices
		return nil
	}
	var items []struct {
		Name      string `json:"name"`
		Character string `json:"character"`
		Look      string `json:"look"`
	}
	if json.Unmarshal(data, &items) == nil {
		for _, item := range items {
			name := strings.TrimSpace(firstNonEmpty(item.Character, item.Name))
			if name != "" && strings.TrimSpace(item.Look) != "" {
				choices[name] = strings.TrimSpace(item.Look)
			}
		}
	}
	*l = choices
	return nil
}

// IsBaseLookName 判断造型名是否指角色本身的基础造型（模型常写“基础造型”“默认”）。
func IsBaseLookName(name string) bool {
	switch NormalizeName(name) {
	case "", "基础", "基础造型", "默认", "默认造型", "初始造型", "初始", "原始造型", "基础形象", "默认形象", "本体", "无":
		return true
	}
	return false
}

// BibleProp 是反复出现、需要保持外观一致的关键道具（法器、信物、兵器等）。
type BibleProp struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Appearance  string `json:"appearance"`
}
type BibleScene struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Appearance  string `json:"appearance"`
}

type WorldAnchor struct {
	EraAnchor         string   `json:"eraAnchor,omitempty"`
	ForbiddenElements []string `json:"forbiddenElements,omitempty"`
	AllowedExceptions []string `json:"allowedExceptions,omitempty"`
}

func (anchor WorldAnchor) Direction() string {
	var lines []string
	if era := strings.TrimSpace(anchor.EraAnchor); era != "" {
		lines = append(lines, "年代、地域与器物："+era)
	}
	if len(anchor.ForbiddenElements) > 0 {
		lines = append(lines, "避开与设定冲突的元素："+strings.Join(anchor.ForbiddenElements, "、"))
	}
	if len(anchor.AllowedExceptions) > 0 {
		lines = append(lines, "原作明确允许的例外（仅在相应情节出现）："+strings.Join(anchor.AllowedExceptions, "、"))
	}
	return strings.Join(lines, "\n")
}

type Bible struct {
	WorldAnchor
	Logline     string           `json:"logline"`
	Tone        string           `json:"tone"`
	VisualRules string           `json:"visualRules"`
	Characters  []BibleCharacter `json:"characters"`
	Props       []BibleProp      `json:"props"`
	Scenes      []BibleScene     `json:"scenes"`
}

type PlannedEpisode struct {
	SourceWindows map[int]SourceWindow `json:"sourceWindows,omitempty"`
	Title         string               `json:"title"`
	Chapters      []int                `json:"chapters"`
	Synopsis      string               `json:"synopsis"`
	Hook          string               `json:"hook"`
	Cliffhanger   string               `json:"cliffhanger"`
}

type ScriptShot struct {
	SourceNumber    string   `json:"sourceNumber,omitempty"`
	SourceSegment   string   `json:"segment,omitempty"`
	Scene           string   `json:"scene"`
	SceneCastID     string   `json:"-"`
	Characters      []string `json:"characters"`
	Props           []string `json:"props"`
	Speaker         string   `json:"speaker"`
	speakerInferred bool
	Dialogue        string  `json:"dialogue"`
	Action          string  `json:"action"`
	ShotSize        string  `json:"shotSize"`
	Camera          string  `json:"camera"`
	DurationSeconds float64 `json:"durationSeconds"`
	ImagePrompt     string  `json:"imagePrompt"`
	VideoPrompt     string  `json:"videoPrompt"`
	SourceQuote     string  `json:"sourceQuote"`
	Transition      string  `json:"transition"`
	// Looks 是本镜出镜角色选用的造型（角色名 → 造型名）；没写的角色用本集默认造型。
	Looks LookChoices `json:"looks"`
}

// UnmarshalJSON 逐字段宽松读取。模型常把时长写成 "3" 或 "3秒"，把角色、道具
// 写成单个字符串而不是数组；任何一处类型偏差都不该让整集镜头作废，因此读不懂的
// 字段按零值处理，镜头是否可用交给 normalizeScriptShots 判断。
func (shot *ScriptShot) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	*shot = ScriptShot{
		Scene:           flexText(fields["scene"]),
		Characters:      flexTextList(fields["characters"]),
		Props:           flexTextList(fields["props"]),
		Speaker:         flexText(fields["speaker"]),
		Dialogue:        flexText(fields["dialogue"]),
		Action:          flexText(fields["action"]),
		ShotSize:        flexText(fields["shotSize"]),
		Camera:          flexText(fields["camera"]),
		DurationSeconds: flexSeconds(fields["durationSeconds"]),
		ImagePrompt:     flexText(fields["imagePrompt"]),
		VideoPrompt:     flexText(fields["videoPrompt"]),
		SourceQuote:     flexText(fields["sourceQuote"]),
		Transition:      flexText(fields["transition"]),
	}
	if raw := fields["looks"]; len(raw) > 0 {
		var looks LookChoices
		if json.Unmarshal(raw, &looks) == nil {
			shot.Looks = looks
		}
	}
	return nil
}

// flexText 读取文本字段：模型偶尔把数字或布尔写进文本字段，这里一律转成文本。
func flexText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	var number float64
	if json.Unmarshal(raw, &number) == nil {
		return strconv.FormatFloat(number, 'f', -1, 64)
	}
	var flag bool
	if json.Unmarshal(raw, &flag) == nil {
		return strconv.FormatBool(flag)
	}
	return ""
}

// flexTextList 读取文本数组：单个字符串（含数字）视为只有一个成员的元素。
func flexTextList(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return nil
	}
	var items []json.RawMessage
	if json.Unmarshal(raw, &items) == nil {
		result := make([]string, 0, len(items))
		for _, item := range items {
			if text := strings.TrimSpace(flexText(item)); text != "" {
				result = append(result, text)
			}
		}
		return result
	}
	if text := strings.TrimSpace(flexText(raw)); text != "" {
		return []string{text}
	}
	return nil
}

// flexSeconds 读取秒数，兼容数字、"3"、"3.5s"、"3秒" 与 "约3秒"。
func flexSeconds(raw json.RawMessage) float64 {
	if len(raw) == 0 {
		return 0
	}
	var value float64
	if json.Unmarshal(raw, &value) == nil {
		return value
	}
	var text string
	if json.Unmarshal(raw, &text) != nil {
		return 0
	}
	text = strings.TrimSpace(text)
	if number, err := strconv.ParseFloat(text, 64); err == nil {
		return number
	}
	start := strings.IndexAny(text, "0123456789")
	if start < 0 {
		return 0
	}
	if start > 0 && (text[start-1] == '-' || text[start-1] == '+') {
		start--
	}
	end := start
	if end < len(text) && (text[end] == '-' || text[end] == '+') {
		end++
	}
	for end < len(text) {
		char := text[end]
		if (char >= '0' && char <= '9') || char == '.' || char == 'e' || char == 'E' {
			end++
			continue
		}
		break
	}
	number, err := strconv.ParseFloat(strings.TrimSuffix(text[start:end], "."), 64)
	if err != nil {
		return 0
	}
	return number
}

// MaxScriptShots 是单集镜头数上限；长集（如 10 分钟）按 3 秒一镜也在范围内。
const MaxScriptShots = 240

var ErrNoJSON = errors.New("模型没有返回可解析的 JSON")

// ExtractJSONObject 容忍模型在 JSON 前后附带代码块或说明文字；
// 模型在结构上留下瑕疵（尾逗号、缺闭合括号、混入正文碎片）时先尝试修补再校验。
func ExtractJSONObject(raw string) (string, error) {
	text := strings.TrimSpace(raw)
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")
	start := strings.Index(text, "{")
	if start < 0 {
		return "", ErrNoJSON
	}
	// 没有闭合花括号说明输出被截断，整段都交给修复流程。
	candidate := text[start:]
	if end := strings.LastIndex(text, "}"); end > start {
		candidate = text[start : end+1]
	}
	if json.Valid([]byte(candidate)) {
		return candidate, nil
	}
	if repaired, ok := repairJSONObject(candidate); ok {
		return repaired, nil
	}
	return "", ErrNoJSON
}

// repairJSONObject 尽力修复结构瑕疵。修补结果必须重新通过 json.Valid，
// 因此合法输入不受影响，修不好的仍然按 ErrNoJSON 返回。
// 先整体修复；修不好再截断到最后一个完整容器之后重试，覆盖尾部混入正文的情况。
func repairJSONObject(text string) (string, bool) {
	if repaired, ok := balanceJSON(text); ok {
		return repaired, true
	}
	if truncated := truncateAfterLastContainer(text); truncated != text {
		return balanceJSON(truncated)
	}
	return "", false
}

// balanceJSON 去掉多余逗号、丢弃字符串外的碎片与不配对的闭合符、补全未闭合括号。
// 裸词只在值位置上保留，用来区分合法字面量（true/false/null）与模型混入正文的英文词。
func balanceJSON(text string) (string, bool) {
	out := make([]byte, 0, len(text)+8)
	stack := make([]byte, 0, 8)
	inString, escaped, expectValue := false, false, true
	for index := 0; index < len(text); index++ {
		char := text[index]
		if inString {
			out = append(out, char)
			switch {
			case escaped:
				escaped = false
			case char == '\\':
				escaped = true
			case char == '"':
				inString, expectValue = false, false
			}
			continue
		}
		switch {
		case char == '"':
			inString, expectValue = true, false
			out = append(out, char)
		case char == '{' || char == '[':
			stack, expectValue = append(stack, char), true
			out = append(out, char)
		case char == '}' || char == ']':
			if len(stack) == 0 || !bracketMatch(stack[len(stack)-1], char) {
				continue
			}
			stack, expectValue = stack[:len(stack)-1], false
			out = append(dropTrailingComma(out), char)
		case char == ',' || char == ':':
			out, expectValue = append(out, char), true
		case isSpaceByte(char):
			out = append(out, char)
		case isNumberByte(char):
			if !expectValue {
				continue
			}
			end := index
			for end < len(text) && isNumberByte(text[end]) {
				end++
			}
			out, expectValue = append(out, text[index:end]...), false
			index = end - 1
		case isWordByte(char):
			if !expectValue {
				continue
			}
			end := index
			for end < len(text) && isWordByte(text[end]) {
				end++
			}
			if word := text[index:end]; word == "true" || word == "false" || word == "null" {
				out, expectValue = append(out, word...), false
			}
			index = end - 1
		}
	}
	out = dropTrailingComma(out)
	for index := len(stack) - 1; index >= 0; index-- {
		if stack[index] == '{' {
			out = append(out, '}')
			continue
		}
		out = append(out, ']')
	}
	if !json.Valid(out) {
		return "", false
	}
	// 修复结果至少要保留一个字符串键：源码里满是说明文字时，补全后可能只剩 `{}`，
	// 那是空壳而不是模型的产物，不能冒充成功。
	hasKey := false
	for _, char := range out {
		if char == '"' {
			hasKey = true
			break
		}
	}
	if !hasKey {
		return "", false
	}
	return string(out), true
}

// truncateAfterLastContainer 截断到最后一个完整容器闭合处，用于尾部混入正文的情况。
func truncateAfterLastContainer(text string) string {
	inString, escaped := false, false
	depth, last := 0, -1
	for index := 0; index < len(text); index++ {
		char := text[index]
		if inString {
			switch {
			case escaped:
				escaped = false
			case char == '\\':
				escaped = true
			case char == '"':
				inString = false
			}
			continue
		}
		switch char {
		case '"':
			inString = true
		case '{', '[':
			depth++
		case '}', ']':
			depth--
			if depth > 0 {
				last = index + 1
			}
		}
	}
	if last <= 0 || last >= len(text) {
		return text
	}
	return text[:last]
}

func dropTrailingComma(out []byte) []byte {
	for len(out) > 0 {
		trimmed := len(out)
		for trimmed > 0 && isSpaceByte(out[trimmed-1]) {
			trimmed--
		}
		if trimmed == 0 || out[trimmed-1] != ',' {
			return out
		}
		out = out[:trimmed-1]
	}
	return out
}

func bracketMatch(open, close byte) bool {
	return open == '{' && close == '}' || open == '[' && close == ']'
}

func isSpaceByte(char byte) bool {
	return char == ' ' || char == '\t' || char == '\n' || char == '\r'
}

func isNumberByte(char byte) bool {
	return (char >= '0' && char <= '9') || char == '-' || char == '+' || char == '.' || char == 'e' || char == 'E'
}

func isWordByte(char byte) bool {
	return (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z')
}

func ParseBible(raw string) (Bible, error) {
	bible, err := parseBibleDocument(raw)
	if err != nil {
		return bible, err
	}
	if len(bible.Characters)+len(bible.Scenes) == 0 {
		return bible, errors.New("作品圣经没有识别到角色或场景")
	}
	return bible, nil
}

// ParseAssetBible 解析与作品圣经相同结构的角色、道具与场景；允许只有道具或场景，供后续集补全新设定。
func ParseAssetBible(raw string) (Bible, error) {
	return parseBibleDocument(raw)
}

func parseBibleDocument(raw string) (Bible, error) {
	var bible Bible
	text, err := ExtractJSONObject(raw)
	// 作品圣经有专用的保守修复：它能认出「[{...}],"name":...」这种被提前闭合的
	// 资产数组，把漏掉的下一个角色/道具接回来。通用提取只交回「第一个合法前缀」，
	// 畸形但可修复的输入会在这里被判成成功，后续角色静默消失，所以只要专用修复
	// 成立就优先采用它（正常 JSON 不会被它改动，changed 为假时返回 false）。
	if repaired, ok := repairBibleJSON(raw); ok {
		text, err = repaired, nil
	}
	if err != nil {
		return bible, err
	}
	if err := json.Unmarshal([]byte(text), &bible); err != nil {
		return bible, err
	}
	seen := map[string]bool{}
	characters := bible.Characters[:0]
	for _, character := range bible.Characters {
		character.Name = strings.TrimSpace(character.Name)
		key := NormalizeName(character.Name)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		character.Looks = normalizeBibleLooks(character)
		characters = append(characters, character)
		if len(characters) >= 24 {
			break
		}
	}
	bible.Characters = characters
	sceneSeen := map[string]bool{}
	scenes := bible.Scenes[:0]
	for _, scene := range bible.Scenes {
		scene.Name = strings.TrimSpace(scene.Name)
		key := NormalizeName(scene.Name)
		if key == "" || sceneSeen[key] {
			continue
		}
		sceneSeen[key] = true
		scenes = append(scenes, scene)
		if len(scenes) >= 16 {
			break
		}
	}
	bible.Scenes = scenes
	propSeen := map[string]bool{}
	props := bible.Props[:0]
	for _, prop := range bible.Props {
		prop.Name = strings.TrimSpace(prop.Name)
		key := NormalizeName(prop.Name)
		if key == "" || propSeen[key] {
			continue
		}
		propSeen[key] = true
		props = append(props, prop)
		if len(props) >= 20 {
			break
		}
	}
	bible.Props = props
	return bible, nil
}

// normalizeBibleLooks 排除基础造型的重复副本；性别、年龄前缀不算换装差异。
func normalizeBibleLooks(character BibleCharacter) BibleLooks {
	result := BibleLooks{}
	seen := map[string]bool{}
	appearances := map[string]bool{}
	for _, prefix := range []string{"", character.Gender, character.Age, character.Gender + character.Age} {
		if strings.TrimSpace(character.Appearance) != "" {
			appearances[NormalizeName(prefix+character.Appearance)] = true
		}
	}
	for _, look := range character.Looks {
		look.Name, look.Appearance = strings.TrimSpace(look.Name), strings.TrimSpace(look.Appearance)
		key := NormalizeName(look.Name)
		appearanceKey := NormalizeName(look.Appearance)
		if look.Name == "" || look.Appearance == "" || IsBaseLookName(look.Name) || seen[key] || appearances[appearanceKey] {
			continue
		}
		seen[key] = true
		appearances[appearanceKey] = true
		look.FromChapter, look.ToChapter = max(look.FromChapter, 0), max(look.ToChapter, 0)
		if look.FromChapter > 0 && look.ToChapter > 0 && look.FromChapter > look.ToChapter {
			look.FromChapter, look.ToChapter = look.ToChapter, look.FromChapter
		}
		result = append(result, look)
		if len(result) >= MaxCharacterLooks {
			break
		}
	}
	return result
}

// ParsePlan 只接受本批章节内的序号，并补齐模型漏掉的章节，保证原文全部被覆盖。
func ParsePlan(raw string, batch []Chapter) ([]PlannedEpisode, error) {
	text, err := ExtractJSONObject(raw)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Episodes []struct {
			SourceWindows map[int]SourceWindow `json:"sourceWindows"`
			Title         string               `json:"title"`
			Chapters      []any                `json:"chapters"`
			Synopsis      string               `json:"synopsis"`
			Hook          string               `json:"hook"`
			Cliffhanger   string               `json:"cliffhanger"`
		} `json:"episodes"`
	}
	if err := json.Unmarshal([]byte(text), &payload); err != nil {
		return nil, err
	}
	allowed := make(map[int]bool, len(batch))
	for _, chapter := range batch {
		allowed[chapter.Index] = true
	}
	covered := map[int]bool{}
	episodes := make([]PlannedEpisode, 0, len(payload.Episodes))
	for _, item := range payload.Episodes {
		episode := PlannedEpisode{Title: strings.TrimSpace(item.Title), Synopsis: strings.TrimSpace(item.Synopsis), Hook: strings.TrimSpace(item.Hook), Cliffhanger: strings.TrimSpace(item.Cliffhanger), SourceWindows: item.SourceWindows}
		if episode.Synopsis == "" {
			continue
		}
		for _, value := range item.Chapters {
			index, ok := anyInt(value)
			if ok && allowed[index] && !slices.Contains(episode.Chapters, index) {
				episode.Chapters = append(episode.Chapters, index)
				covered[index] = true
			}
		}
		if len(episode.Chapters) == 0 {
			continue
		}
		slices.Sort(episode.Chapters)
		if episode.Title == "" {
			episode.Title = truncateRunes(episode.Synopsis, 10)
		}
		episodes = append(episodes, episode)
	}
	for _, chapter := range batch {
		if covered[chapter.Index] {
			continue
		}
		span := slices.IndexFunc(episodes, func(episode PlannedEpisode) bool {
			return episode.Chapters[0] < chapter.Index && chapter.Index < episode.Chapters[len(episode.Chapters)-1]
		})
		if span >= 0 {
			chapters := episodes[span].Chapters
			position, _ := slices.BinarySearch(chapters, chapter.Index)
			episodes[span].Chapters = slices.Insert(chapters, position, chapter.Index)
			continue
		}
		episodes = append(episodes, PlannedEpisode{Title: chapter.Title, Chapters: []int{chapter.Index}, Synopsis: truncateRunes(strings.TrimSpace(chapter.Text), 120)})
	}
	if len(episodes) == 0 {
		return nil, errors.New("分集规划为空")
	}
	slices.SortStableFunc(episodes, func(left, right PlannedEpisode) int {
		return cmp.Compare(left.Chapters[0], right.Chapters[0])
	})
	if err := validatePlanWindows(episodes, batch); err != nil {
		return nil, err
	}
	return episodes, nil
}

func ParseScript(raw string) ([]ScriptShot, error) {
	text, err := ExtractJSONObject(raw)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Shots []ScriptShot `json:"shots"`
	}
	if err := json.Unmarshal([]byte(text), &payload); err != nil {
		return nil, err
	}
	return normalizeScriptShots(payload.Shots)
}

// normalizeScriptShots 清理镜头字段。只有台词的镜头必须保留，否则台词会被静默丢掉。
func normalizeScriptShots(items []ScriptShot) ([]ScriptShot, error) {
	shots := make([]ScriptShot, 0, len(items))
	for _, shot := range items {
		shot.ImagePrompt = strings.TrimSpace(shot.ImagePrompt)
		shot.Action = strings.TrimSpace(shot.Action)
		shot.Dialogue = strings.TrimSpace(shot.Dialogue)
		shot.Speaker = strings.TrimSpace(shot.Speaker)
		if shot.ImagePrompt == "" && shot.Action == "" && shot.Dialogue == "" {
			continue
		}
		if shot.Action == "" && shot.ImagePrompt == "" {
			shot.Action = firstNonEmpty(shot.Speaker, "人物") + "说话"
		}
		if shot.ImagePrompt == "" {
			shot.ImagePrompt = shot.Action
		}
		if shot.Dialogue == "" {
			shot.Speaker = ""
		}
		if len(shots) == MaxScriptShots {
			return nil, fmt.Errorf("单集最多 %d 个镜头，请从第 %d 镜起拆到下一集", MaxScriptShots, MaxScriptShots+1)
		}
		shots = append(shots, shot)
	}
	if len(shots) == 0 {
		return nil, errors.New("分镜脚本没有可用镜头")
	}
	return shots, nil
}

// ScriptCast 是剧本里新出现、设定表还没有的角色、道具、场景或造型，用于即时建档时补全外观与声线。
// Kind 为 look 时 Name 是角色名、Look 是新造型名、Appearance 是这套造型的外观。
type ScriptCast struct {
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	Look       string `json:"look"`
	Appearance string `json:"appearance"`
	Voice      string `json:"voice"`
}

// ScriptEpisode 是逐集追加的集在剧本阶段补写的梗概、钩子与悬念。
type ScriptEpisode struct {
	Synopsis    string `json:"synopsis"`
	Hook        string `json:"hook"`
	Cliffhanger string `json:"cliffhanger"`
}

// ParseScriptEpisode 读取剧本返回的本集梗概；没有时返回零值。
func ParseScriptEpisode(raw string) ScriptEpisode {
	text, err := ExtractJSONObject(raw)
	if err != nil {
		return ScriptEpisode{}
	}
	var payload struct {
		Episode ScriptEpisode `json:"episode"`
	}
	_ = json.Unmarshal([]byte(text), &payload)
	return ScriptEpisode{Synopsis: strings.TrimSpace(payload.Episode.Synopsis), Hook: strings.TrimSpace(payload.Episode.Hook), Cliffhanger: strings.TrimSpace(payload.Episode.Cliffhanger)}
}

// ParseScriptCast 读取剧本返回的新设定；字段缺失或格式不对时返回空，不影响镜头解析。
func ParseScriptCast(raw string) []ScriptCast {
	text, err := ExtractJSONObject(raw)
	if err != nil {
		return nil
	}
	var payload struct {
		Cast []ScriptCast `json:"cast"`
	}
	if json.Unmarshal([]byte(text), &payload) != nil {
		return nil
	}
	result := make([]ScriptCast, 0, len(payload.Cast))
	for _, item := range payload.Cast {
		item.Kind, item.Name, item.Look = strings.TrimSpace(item.Kind), strings.TrimSpace(item.Name), strings.TrimSpace(item.Look)
		if item.Name == "" || (item.Kind != "character" && item.Kind != "prop" && item.Kind != "scene" && item.Kind != "look") {
			continue
		}
		item.Appearance, item.Voice = strings.TrimSpace(item.Appearance), strings.TrimSpace(item.Voice)
		// 新造型必须有造型名与外观，否则建出来的参考图没有依据。
		if item.Kind == "look" && (item.Look == "" || IsBaseLookName(item.Look) || item.Appearance == "") {
			continue
		}
		result = append(result, item)
	}
	return result
}

func anyInt(value any) (int, bool) {
	switch v := value.(type) {
	case float64:
		return int(v), true
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(v))
		return n, err == nil
	}
	return 0, false
}
