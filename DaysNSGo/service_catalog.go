package main

import "strings"

type servicePreset struct {
	name, keywords string
	tile           service
}

type serviceGroup struct {
	name    string
	presets []servicePreset
}

// Keep stored IDs independent of the display name and artwork filename.
func brand(id, name, aliases, icon string, top, bottom, tint uint32) servicePreset {
	if icon == "" {
		icon = id
	}
	return servicePreset{name, serviceKey(name + "|" + id + "|" + aliases), service{id: id, mark: serviceMark(icon), top: top, bottom: bottom, tint: tint}}
}

func monogram(id, name, aliases, glyph string, top, bottom uint32) servicePreset {
	return servicePreset{name, serviceKey(name + "|" + id + "|" + aliases), service{id: id, glyph: glyph, top: top, bottom: bottom}}
}

func serviceKey(text string) string {
	return strings.ReplaceAll(strings.ToLower(strings.TrimSpace(text)), " ", "")
}

var serviceGroups = []serviceGroup{
	{"音乐", []servicePreset{
		brand("netease", "网易云音乐", "网易云|网抑云|黑胶|wyy", "neteasecloudmusic", 0xff5157, 0xe41425, 0xffffff),
		monogram("qqmusic", "QQ音乐", "绿钻|qqyy", "♫", 0x31df99, 0x00a769),
		brand("applemusic", "Apple Music", "苹果音乐", "", 0xff6477, 0xf31c44, 0xffffff),
		brand("spotify", "Spotify", "声田", "", 0x262829, 0x090a0b, 0x1ed760),
		brand("youtubemusic", "YouTube Music", "油管音乐|ytmusic", "", 0xff5353, 0xdb0814, 0xffffff),
		monogram("kugou", "酷狗音乐", "酷狗", "K", 0x44bcff, 0x127cf5),
		brand("soundcloud", "SoundCloud", "", "", 0xff9553, 0xf64c12, 0xffffff),
		brand("amazonmusic", "Amazon Music", "亚马逊音乐", "", 0x316cf0, 0x492bc4, 0x60f4ff),
	}},
	{"影视", []servicePreset{
		brand("bilibili", "哔哩哔哩", "b站|大会员|bili", "", 0xff92b4, 0xf05a89, 0xffffff),
		monogram("tencentvideo", "腾讯视频", "腾讯|txsp", "▶", 0x32bdff, 0x176cee),
		monogram("iqiyi", "爱奇艺", "奇异果|aqy", "爱", 0x3edb72, 0x05ad46),
		monogram("youku", "优酷", "优酷视频", "优", 0x3fcefe, 0x1686ff),
		monogram("mangotv", "芒果 TV", "芒果", "M", 0xffb33a, 0xff6200),
		brand("netflix", "Netflix", "网飞|奈飞", "", 0x272729, 0x050506, 0xff1424),
		brand("youtube", "YouTube", "油管|premium", "", 0xff5050, 0xe60000, 0xffffff),
		brand("appletv", "Apple TV+", "苹果电视", "", 0x414348, 0x090a0c, 0xffffff),
		brand("primevideo", "Prime Video", "亚马逊视频", "", 0x309cfa, 0x125cc7, 0xffffff),
		brand("hbo", "HBO Max", "", "", 0x7546e5, 0x2419a7, 0xffffff),
		monogram("disney", "Disney+", "迪士尼", "D", 0x158796, 0x05384e),
	}},
	{"云盘", []servicePreset{
		brand("icloud", "iCloud+", "苹果云", "", 0x55cafa, 0x2079ed, 0xffffff),
		brand("baidu", "百度网盘", "百度云|bdwp", "", 0x458fff, 0x2347eb, 0xffffff),
		monogram("aliyundrive", "阿里云盘", "阿里云|阿里网盘", "云", 0xa179ff, 0x6036e8),
		monogram("quark", "夸克网盘", "夸克", "Q", 0x428fff, 0x2250f7),
		brand("googleone", "Google One", "谷歌云盘|googledrive", "googledrive", 0x49c58d, 0x09976b, 0xffffff),
		brand("dropbox", "Dropbox", "", "", 0x4286ff, 0x0151e8, 0xffffff),
		brand("huawei", "华为云空间", "华为云", "", 0xf45c68, 0xc31424, 0xffffff),
		brand("xiaomi", "小米云服务", "小米云", "", 0xffa33b, 0xf75908, 0xffffff),
		monogram("onedrive", "OneDrive", "微软云盘", "云", 0x3dbdf9, 0x155cc2),
	}},
	{"AI", []servicePreset{
		brand("chatgpt", "ChatGPT", "openai|gpt", "openai", 0x36bea3, 0x08886f, 0xffffff),
		brand("claude", "Claude", "anthropic", "", 0xe99371, 0xc35a35, 0xffffff),
		brand("gemini", "Gemini", "googlegemini|谷歌ai", "googlegemini", 0x739dff, 0x9155df, 0xffffff),
		brand("perplexity", "Perplexity", "", "", 0x309ca8, 0x136064, 0xffffff),
		brand("githubcopilot", "GitHub Copilot", "copilot", "", 0x4a4b55, 0x15161b, 0xffffff),
		monogram("cursor", "Cursor", "", "C", 0x45484d, 0x101114),
	}},
	{"工具", []servicePreset{
		monogram("microsoft365", "Microsoft 365", "office|微软365|m365", "M", 0x547bff, 0x6633d8),
		monogram("wps", "WPS Office", "金山文档", "W", 0xff6868, 0xe13232),
		brand("notion", "Notion", "", "", 0x48494a, 0x131415, 0xffffff),
		brand("figma", "Figma", "", "", 0xb18bff, 0x7638ef, 0xffffff),
		brand("canva", "Canva", "可画", "", 0x09c7cf, 0x7554ee, 0xffffff),
		brand("adobe", "Adobe CC", "creativecloud|摄影计划", "adobecreativecloud", 0xff5446, 0xd90808, 0xffffff),
		brand("jetbrains", "JetBrains", "idea|goland|pycharm", "", 0xf83a90, 0x8440e5, 0xffffff),
		brand("1password", "1Password", "密码", "", 0x5ca7ff, 0x2055cc, 0xffffff),
		brand("todoist", "Todoist", "待办", "", 0xf66558, 0xd13326, 0xffffff),
	}},
	{"阅读", []servicePreset{
		brand("weread", "微信读书", "微信阅读|wxds", "wechat", 0x4fadff, 0x1c70ea, 0xffffff),
		brand("zhihu", "知乎盐选", "知乎|盐选会员", "", 0x4facff, 0x1262ec, 0xffffff),
		brand("doubanread", "豆瓣阅读", "豆瓣", "", 0x42bd91, 0x128356, 0xffffff),
		brand("duolingo", "多邻国", "", "", 0x88dc38, 0x44b300, 0xffffff),
		brand("audible", "Audible", "有声书", "", 0xffba36, 0xe87b00, 0xffffff),
		monogram("ximalaya", "喜马拉雅", "听书|xmly", "喜", 0xff8a47, 0xf34319),
	}},
	{"生活", []servicePreset{
		brand("taobao", "88VIP", "淘宝|天猫", "", 0xff953c, 0xfa5305, 0xffffff),
		monogram("jdplus", "京东 PLUS", "京东|jd", "京", 0xff5852, 0xdc0b1c),
		brand("meituan", "美团会员", "美团|神会员", "", 0xffe35c, 0xffbc14, 0x382b10),
		brand("amazonprime", "Amazon Prime", "亚马逊会员", "", 0x3c9ef9, 0x0869c1, 0xffffff),
		brand("qqvip", "QQ会员", "超级会员|svip", "tencentqq", 0x4eb9fc, 0x137af3, 0xffffff),
		brand("weibo", "微博会员", "微博", "sinaweibo", 0xff6f46, 0xde142b, 0xffffff),
		brand("telegram", "Telegram", "电报", "", 0x50c5ff, 0x1385d1, 0xffffff),
	}},
	{"游戏", []servicePreset{
		brand("playstation", "PS Plus", "索尼|psn|ps+", "", 0x316ce8, 0x0a36ac, 0xffffff),
		brand("nintendoswitch", "Switch Online", "任天堂|nso", "", 0xff5145, 0xdc0015, 0xffffff),
		brand("applearcade", "Apple Arcade", "苹果游戏", "", 0xf45d86, 0xcc2548, 0xffffff),
		monogram("xbox", "Game Pass", "xgp|微软游戏", "X", 0x3eb557, 0x10762a),
		brand("discord", "Discord Nitro", "", "", 0x7a8aff, 0x4952db, 0xffffff),
	}},
}

var serviceCatalog = func() map[string]*servicePreset {
	index := make(map[string]*servicePreset)
	for _, group := range serviceGroups {
		for i := range group.presets {
			p := &group.presets[i]
			index[p.tile.id] = p
		}
	}
	return index
}()

func (draft *editorState) selectedService() string {
	if id := draft.Service.Get(); id != "" {
		return id
	}
	return serviceForTitle(draft.Title.Get())
}

// Loose search keywords like “会员” and “premium” are not brand names.
func serviceForTitle(title string) string {
	key := serviceKey(title)
	if key == "" {
		return ""
	}
	for _, suffix := range []string{"会员", "年卡", "月卡", "订阅"} {
		key = strings.TrimSuffix(key, suffix)
	}
	if serviceCatalog[key] != nil {
		return key
	}
	for _, group := range serviceGroups {
		for _, p := range group.presets {
			if strings.HasPrefix(p.keywords, key+"|") {
				return p.tile.id
			}
		}
	}
	switch {
	case strings.Contains(key, "网易云"), strings.Contains(key, "netease"):
		return "netease"
	case strings.Contains(key, "icloud"):
		return "icloud"
	case strings.Contains(key, "bilibili"), strings.Contains(key, "b站"):
		return "bilibili"
	case strings.Contains(key, "网飞"), strings.Contains(key, "netflix"):
		return "netflix"
	case strings.Contains(key, "spotify"):
		return "spotify"
	}
	return customServiceID
}
