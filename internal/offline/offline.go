// Package offline provides embedded offline translation for common
// words and short phrases, used when the network is unreachable (or as
// an instant answer for single-word lookups). Entries are bidirectional:
// English→Chinese and Chinese→English. The user's own glossary
// (settings) is layered on top and takes precedence.
package offline

import (
	"strings"
	"sync"
)

// entry is one dictionary pair; en and zh are each other's translations.
type entry struct{ en, zh string }

// builtins covers high-frequency tech/office/everyday words and short
// phrases. Keep the table curated: quality over coverage — an offline
// dictionary that guesses wrong is worse than one that admits it doesn't
// know.
var builtins = []entry{
	// tech / dev
	{"file", "文件"}, {"folder", "文件夹"}, {"directory", "目录"},
	{"save", "保存"}, {"open", "打开"}, {"close", "关闭"}, {"exit", "退出"},
	{"copy", "复制"}, {"paste", "粘贴"}, {"cut", "剪切"}, {"delete", "删除"},
	{"undo", "撤销"}, {"redo", "重做"}, {"search", "搜索"}, {"find", "查找"},
	{"replace", "替换"}, {"download", "下载"}, {"upload", "上传"},
	{"install", "安装"}, {"uninstall", "卸载"}, {"update", "更新"},
	{"upgrade", "升级"}, {"restart", "重启"}, {"shutdown", "关机"},
	{"login", "登录"}, {"logout", "退出登录"}, {"password", "密码"},
	{"username", "用户名"}, {"account", "账户"}, {"settings", "设置"},
	{"preferences", "偏好设置"}, {"help", "帮助"}, {"about", "关于"},
	{"error", "错误"}, {"warning", "警告"}, {"success", "成功"},
	{"failed", "失败"}, {"loading", "加载中"}, {"retry", "重试"},
	{"cancel", "取消"}, {"confirm", "确认"}, {"ok", "好的"},
	{"yes", "是"}, {"no", "否"}, {"apply", "应用"}, {"submit", "提交"},
	{"reset", "重置"}, {"default", "默认"}, {"new", "新建"}, {"edit", "编辑"},
	{"network", "网络"}, {"server", "服务器"}, {"client", "客户端"},
	{"database", "数据库"}, {"cache", "缓存"}, {"memory", "内存"},
	{"disk", "磁盘"}, {"cpu", "处理器"}, {"version", "版本"},
	{"release", "发布"}, {"build", "构建"}, {"deploy", "部署"},
	{"commit", "提交"}, {"branch", "分支"}, {"merge", "合并"},
	{"push", "推送"}, {"pull", "拉取"}, {"clone", "克隆"},
	{"repository", "仓库"}, {"issue", "议题"}, {"request", "请求"},
	{"response", "响应"}, {"header", "请求头"}, {"body", "请求体"},
	{"token", "令牌"}, {"key", "密钥"}, {"secret", "密钥"},
	{"timeout", "超时"}, {"connection", "连接"}, {"online", "在线"},
	{"offline", "离线"}, {"enabled", "已启用"}, {"disabled", "已禁用"},
	{"start", "启动"}, {"stop", "停止"}, {"pause", "暂停"}, {"resume", "继续"},
	{"run", "运行"}, {"test", "测试"}, {"debug", "调试"}, {"log", "日志"},
	{"window", "窗口"}, {"menu", "菜单"}, {"button", "按钮"}, {"page", "页面"},
	{"home", "主页"}, {"back", "返回"}, {"next", "下一步"}, {"previous", "上一步"},
	{"finish", "完成"}, {"done", "完成"}, {"loading…", "加载中…"},
	// everyday
	{"hello", "你好"}, {"hi", "你好"}, {"thanks", "谢谢"},
	{"thank you", "谢谢你"}, {"please", "请"}, {"sorry", "抱歉"},
	{"good morning", "早上好"}, {"good afternoon", "下午好"},
	{"good evening", "晚上好"}, {"good night", "晚安"},
	{"goodbye", "再见"}, {"bye", "再见"}, {"welcome", "欢迎"},
	{"name", "名字"}, {"age", "年龄"}, {"email", "电子邮件"},
	{"phone", "电话"}, {"address", "地址"}, {"date", "日期"},
	{"time", "时间"}, {"today", "今天"}, {"tomorrow", "明天"},
	{"yesterday", "昨天"}, {"week", "周"}, {"month", "月"}, {"year", "年"},
	{"apple", "苹果"}, {"water", "水"}, {"food", "食物"}, {"money", "钱"},
	{"work", "工作"}, {"home", "家"}, {"friend", "朋友"}, {"love", "爱"},
	{"book", "书"}, {"music", "音乐"}, {"movie", "电影"}, {"photo", "照片"},
	// phrases
	{"not found", "未找到"}, {"no results", "没有结果"},
	{"are you sure", "你确定吗"}, {"do you want to continue", "是否继续"},
	{"please wait", "请稍候"}, {"try again", "再试一次"},
	{"something went wrong", "出了点问题"}, {"out of range", "超出范围"},
	{"access denied", "拒绝访问"}, {"permission denied", "没有权限"},
	{"invalid input", "输入无效"}, {"required field", "必填项"},
	{"in progress", "进行中"}, {"coming soon", "即将推出"},
	{"read more", "阅读更多"}, {"learn more", "了解更多"}, {"sign in", "登录"},
	{"sign up", "注册"}, {"sign out", "退出登录"}, {"forgot password", "忘记密码"},
	{"remember me", "记住我"}, {"get started", "开始使用"}, {"read the docs", "阅读文档"},
}

// zh2en holds the Chinese→English pairs derived from builtins at init.
var zh2en = map[string]string{}

func init() {
	for _, e := range builtins {
		zh2en[e.zh] = e.en
	}
}

// userMu guards the user glossary, which can be reloaded at runtime.
var (
	userMu sync.RWMutex
	userEn map[string]string // term (lowercased) -> zh
	userZh map[string]string // term -> en
)

// SetUserGlossary loads the user's "term = translation" lines for offline
// use. Terms are matched case-insensitively; either direction works.
func SetUserGlossary(glossary string) {
	en := map[string]string{}
	zh := map[string]string{}
	for _, line := range strings.Split(glossary, "\n") {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		sep := strings.IndexAny(t, "=→")
		arrow := strings.Index(t, "->")
		if arrow >= 0 && (sep < 0 || arrow < sep) {
			sep = arrow
		}
		if sep < 0 {
			continue
		}
		term := strings.TrimSpace(t[:sep])
		trans := strings.TrimSpace(t[sep:])
		trans = strings.TrimPrefix(trans, "=")
		trans = strings.TrimPrefix(trans, "->")
		trans = strings.TrimPrefix(trans, "→")
		trans = strings.TrimSpace(trans)
		if term == "" || trans == "" {
			continue
		}
		low := strings.ToLower(term)
		if isCJKWord(term) {
			zh[term] = trans
		} else {
			en[low] = trans
		}
	}
	userMu.Lock()
	userEn, userZh = en, zh
	userMu.Unlock()
}

func isCJKWord(s string) bool {
	for _, r := range s {
		if r >= 0x2E80 && r <= 0x9FFF {
			return true
		}
	}
	return false
}

// Lookup translates a single word or short phrase exactly (case-
// insensitive for English). Multi-word English phrases fall back to
// word-by-word CC-CEDICT lookup joined with spaces ("deployment failed" →
// "部署 失败") — crude but useful offline. Returns "" when not found.
// User glossary wins over builtins.
func Lookup(text string) string {
	t := strings.TrimSpace(text)
	if t == "" {
		return ""
	}
	userMu.RLock()
	defer userMu.RUnlock()
	if isCJKWord(t) {
		if v, ok := userZh[t]; ok {
			return v
		}
		if v := zh2en[t]; v != "" {
			return v
		}
		return CedictLookupZh(t)
	}
	low := strings.ToLower(t)
	if v, ok := userEn[low]; ok {
		return v
	}
	if v := builtinEn(low); v != "" {
		return v
	}
	if v := CedictLookupEn(low); v != "" {
		return v
	}
	// Word-by-word fallback for SHORT multi-word English phrases (≤6
	// words): an offline lookup aid ("deployment failed" → "部署 失败").
	// Full sentences are NOT translated word-by-word — the result reads
	// as garbage ("characters" → "品质"); they fail with a clear message
	// instead. Stopwords (is/the/of…) are glue: skipped, not looked up.
	words := strings.Fields(low)
	if len(words) < 2 || len(words) > 6 {
		return ""
	}
	var parts []string
	for _, w := range words {
		w = strings.Trim(w, ".,;:!?()[]'\"")
		if w == "" || stopwords[w] {
			continue
		}
		if v, ok := userEn[w]; ok {
			parts = append(parts, v)
			continue
		}
		if v := builtinEn(w); v != "" {
			parts = append(parts, v)
			continue
		}
		if v := CedictLookupEn(w); v != "" {
			parts = append(parts, v)
			continue
		}
		// Plural fallback: CEDICT lists singular forms ("character",
		// not "characters").
		if strings.HasSuffix(w, "s") && len(w) > 3 {
			if v := CedictLookupEn(w[:len(w)-1]); v != "" {
				parts = append(parts, v)
				continue
			}
		}
		return "" // one unknown word: no confident offline answer
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, " ")
}

// stopwords are English function words with no dictionary meaning for
// word-by-word offline assembly.
var stopwords = map[string]bool{
	"is": true, "are": true, "was": true, "were": true, "be": true,
	"the": true, "a": true, "an": true, "of": true, "to": true,
	"in": true, "on": true, "at": true, "for": true, "with": true,
	"and": true, "or": true, "but": true, "not": true, "it": true,
	"this": true, "that": true, "too": true, "very": true, "so": true,
}

func builtinEn(low string) string {
	for _, e := range builtins {
		if e.en == low {
			return e.zh
		}
	}
	return ""
}

// TranslateLine is the offline fallback for a single line of text: it
// keeps protected/technical tokens verbatim (paths, numbers, code), and
// translates translatable segments through the dictionaries. Segments
// with no dictionary hit stay in the original language — the result is a
// best-effort mixed translation, never a failure. This is the offline
// safety net when the model is unreachable. toEnglish: translate CJK
// runs to English (Chinese source); false translates ASCII words to
// Chinese (English source).
func TranslateLine(line string, toEnglish bool) string {
	// Split by whitespace: a whitespace-delimited token containing "/" or
	// "." (paths, URLs, file names, versions) is technical as a whole and
	// stays verbatim — translating its sub-words would corrupt
	// "/var/log/app.log" into "/var/日志/app.日志".
	var b strings.Builder
	for _, w := range strings.Fields(line) {
		if toEnglish {
			// CJK token: walk with longest-match translation.
			if isCJKWord(w) {
				b.WriteString(translateCJKRun(w))
			} else {
				b.WriteString(w) // ASCII/punct in zh→en: keep (labels, code)
			}
			b.WriteByte(' ')
			continue
		}
		// en→zh: paths/versions/numbers stay verbatim.
		if strings.ContainsAny(w, "/.") || IsProtected(w) {
			b.WriteString(w)
			b.WriteByte(' ')
			continue
		}
		for i, n := 0, len(w); i < n; {
			c := w[i]
			if c >= 0x80 {
				_, size := decodeRune(w[i:])
				b.WriteString(w[i : i+size])
				i += size
				continue
			}
			if isWordByte(c) {
				s2 := i
				for i < n && isWordByte(w[i]) {
					i++
				}
				tok := w[s2:i]
				low := strings.ToLower(tok)
				if stopwords[low] || len(low) == 1 {
					b.WriteString(tok)
					continue
				}
				if v := lookupWord(low); v != "" {
					b.WriteString(v)
				} else if strings.HasSuffix(low, "s") && len(low) > 3 {
					if v := lookupWord(low[:len(low)-1]); v != "" {
						b.WriteString(v)
					} else {
						b.WriteString(tok) // unknown: keep
					}
				} else {
					b.WriteString(tok) // unknown: keep
				}
				continue
			}
			b.WriteByte(c)
			i++
		}
		b.WriteByte(' ')
	}
	return strings.TrimRight(b.String(), " ")
}

// decodeRune returns the first rune and its byte size.
func decodeRune(s string) (rune, int) {
	for i, r := range s {
		_ = i
		return r, len(string(r))
	}
	return 0, 0
}

// lookupZh translates a CJK run via user glossary then CC-CEDICT,
// trying progressively shorter prefixes (CJK runs may span words the
// dictionary knows individually).
func lookupZh(run string) string {
	userMu.RLock()
	v, ok := userZh[run]
	userMu.RUnlock()
	if ok {
		return v
	}
	if v := zh2en[run]; v != "" {
		return v
	}
	return CedictLookupZh(run)
}

func isWordByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' ||
		c >= '0' && c <= '9' || c == '_' || c == '-' ||
		c >= 0x80 // multi-byte (CJK) treated as one run
}

// lookupWord checks user glossary, builtins, then CC-CEDICT.
func lookupWord(low string) string {
	userMu.RLock()
	v, ok := userEn[low]
	userMu.RUnlock()
	if ok {
		return v
	}
	if v := builtinEn(low); v != "" {
		return v
	}
	return CedictLookupEn(low)
}

// translateCJKRun walks a CJK run, emitting the longest dictionary match
// at each position; unmatched characters pass through unchanged.
func translateCJKRun(run string) string {
	var b strings.Builder
	rs := []rune(run)
	for i := 0; i < len(rs); {
		matched := false
		for l := len(rs) - i; l >= 2; l-- {
			cand := string(rs[i : i+l])
			if v := lookupZh(cand); v != "" {
				if b.Len() > 0 && !strings.HasSuffix(b.String(), " ") {
					b.WriteByte(' ')
				}
				b.WriteString(v)
				i += l
				matched = true
				break
			}
		}
		if !matched {
			b.WriteRune(rs[i])
			i++
		}
	}
	return b.String()
}

// IsProtected reports whether a token is technical (paths, numbers,
// identifiers) and must survive translation verbatim.
func IsProtected(tok string) bool {
	// Digits-only or containing digits are technical (ports, versions).
	hasDigit := false
	hasAlpha := false
	for i := 0; i < len(tok); i++ {
		c := tok[i]
		if c >= '0' && c <= '9' {
			hasDigit = true
		}
		if c >= 'a' && c <= 'z' && c != 'a' || c >= 'A' && c <= 'Z' {
			hasAlpha = true
		}
	}
	if hasDigit {
		return true
	}
	// Path/identifier shapes: contains / . _ and no spaces (it's one token).
	if strings.ContainsAny(tok, "/_.") {
		return true
	}
	_ = hasAlpha
	return false
}
