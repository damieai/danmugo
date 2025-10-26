package models

import "time"

// Anime 对应于 DandanPlay API 中的番剧信息
type Anime struct {
	AnimeID         int       `json:"animeId"`
	BangumiID       string    `json:"bangumiId"` // 使用字符串以兼容原始实现
	AnimeTitle      string    `json:"animeTitle"`
	Type            string    `json:"type"`
	TypeDescription string    `json:"typeDescription"`
	ImageURL        string    `json:"imageUrl"`
	StartDate       string    `json:"startDate"` // 保持为字符串以匹配原始格式
	EpisodeCount    int       `json:"episodeCount"`
	Rating          float64   `json:"rating"`
	IsFavorited     bool      `json:"isFavorited"`
	Links           []Link    `json:"-"` // 不直接暴露在搜索结果中，但在内部使用
}

// Link 代表一个可播放的链接/剧集源
type Link struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

// Episode 对应于番剧详情中的单集信息
type Episode struct {
	SeasonID      string `json:"seasonId"`
	EpisodeID     int    `json:"episodeId"`
	EpisodeTitle  string `json:"episodeTitle"`
	EpisodeNumber string `json:"episodeNumber"`
	AirDate       string `json:"airDate"`
}

// Comment 对应于弹幕信息
type Comment struct {
	CID      int64   `json:"cid"`      // 弹幕ID
	P        string  `json:"p"`        // 时间,模式,颜色,用户ID
	M        string  `json:"m"`        // 弹幕内容
	Provider string  `json:"provider"` // 弹幕来源，可选
}

// SearchResponse 是 /search/anime 接口的响应结构
type SearchResponse struct {
	ErrorCode    int     `json:"errorCode"`
	Success      bool    `json:"success"`
	ErrorMessage string  `json:"errorMessage"`
	Animes       []Anime `json:"animes"`
}

// Match 对应于 /match 接口返回的匹配结果
type Match struct {
	EpisodeID       int    `json:"episodeId"`
	AnimeID         int    `json:"animeId"`
	AnimeTitle      string `json:"animeTitle"`
	EpisodeTitle    string `json:"episodeTitle"`
	Type            string `json:"type"`
	TypeDescription string `json:"typeDescription"`
	Shift           int    `json:"shift"`
	ImageURL        string `json:"imageUrl"`
}

// MatchResponse 是 /match 接口的响应结构
type MatchResponse struct {
	ErrorCode    int     `json:"errorCode"`
	Success      bool    `json:"success"`
	ErrorMessage string  `json:"errorMessage"`
	IsMatched    bool    `json:"isMatched"`
	Matches      []Match `json:"matches"`
}

// BangumiSeason 对应于番剧详情中的季度信息
type BangumiSeason struct {
	ID           string `json:"id"`
	AirDate      string `json:"airDate"`
	Name         string `json:"name"`
	EpisodeCount int    `json:"episodeCount"`
}

// BangumiDetail 包含一个番剧的详细信息
type BangumiDetail struct {
	AnimeID         int             `json:"animeId"`
	BangumiID       string          `json:"bangumiId"`
	AnimeTitle      string          `json:"animeTitle"`
	ImageURL        string          `json:"imageUrl"`
	IsOnAir         bool            `json:"isOnAir"`
	AirDay          int             `json:"airDay"`
	IsFavorited     bool            `json:"isFavorited"`
	Rating          float64         `json:"rating"`
	Type            string          `json:"type"`
	TypeDescription string          `json:"typeDescription"`
	Seasons         []BangumiSeason `json:"seasons"`
	Episodes        []Episode       `json:"episodes"`
}

// BangumiResponse 是 /bangumi/:animeId 接口的响应结构
type BangumiResponse struct {
	ErrorCode    int            `json:"errorCode"`
	Success      bool           `json:"success"`
	ErrorMessage string         `json:"errorMessage"`
	Bangumi      *BangumiDetail `json:"bangumi"`
}

// CommentResponse 是 /comment/:commentId 接口的响应结构
type CommentResponse struct {
	Count    int       `json:"count"`
	Comments []Comment `json:"comments"`
}
