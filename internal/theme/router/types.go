package router

import (
	"openolah/internal/extension/content"
)

type PageData struct {
	Site            SiteData
	Posts           []*content.Post
	Post            *content.Post
	Page            *content.SinglePage
	Tag             *content.Tag
	Category        *content.Category
	Tags            interface{}
	Categories      interface{}
	PageType        string
	TotalPosts      int
	TotalCategories int
	Pagination      *PaginationData
	CurrentYear     int
	WordCount       int
	ReadTime        int
	Stats           PostStatsView
	ArchivePosts    map[int][]*content.Post
	ArchiveYears    []int
	TagNameMap      map[string]string
}

type PostStatsView struct {
	Visit   int
	Upvote  int
	Comment int
}

type PaginationData struct {
	Page     int
	Size     int
	Total    int
	HasPrev  bool
	HasNext  bool
	PrevPage int
	NextPage int
	Pages    []int
}

type SiteData struct {
	Title                   string
	Description             string
	URL                     string
	Logo                    string
	Subtitle                string
	BannerEnable            bool
	BannerSrc               string
	BannerPosition          string
	BannerCreditEnable      bool
	BannerCreditText        string
	BannerCreditUrl         string
	ColorScheme             string
	EnableChangeColorScheme bool
	ThemeColorFixed         bool
	AuthorName              string
	AuthorBio               string
	AuthorAvatar            string
	AuthorURL               string
	ThemeColorHue           int
	NavLinks                []NavLink
	SocialLinks             []SocialLink
	ICP                     string
	ICPLink                 string
	GonganBeian             string
	GonganBeianLink         string
	PostsPerPage            int
	TOCEnable               bool
	TOCDepth                int
	ProfileEnable           bool
	ProfileAutoName         bool
	ProfileAutoBio          bool
	ProfileAutoAvatar       bool
	ProfileName             string
	ProfileBio              string
	ProfileAvatar           string
	ProfileURL              string
	ProfileSocialMedia      []ProfileSocialLink
	SidebarWidgets          []SidebarWidget
	FooterInfo              string
}

type NavLink struct {
	Name     string
	Url      string
	Icon     string
	External bool
}

type SocialLink struct {
	Name     string
	Url      string
	Icon     string
	External bool
}

type ProfileSocialLink struct {
	Icon    string
	Url     string
	Text    string
	UrlType string
}

type SidebarWidget struct {
	Value string
	HTML  string
}
