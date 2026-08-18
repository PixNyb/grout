package artutil

type ArtKind string

const (
	ArtKindNone            ArtKind = ""
	ArtKindDefault         ArtKind = "Box2D"
	ArtKindBox2D           ArtKind = "Box2D"
	ArtKindBox2DSide       ArtKind = "Box2DSide"
	ArtKindBox2DBack       ArtKind = "Box2DBack"
	ArtKindBox3D           ArtKind = "Box3D"
	ArtKindMixImage        ArtKind = "MixImage"
	ArtKindMixImageV2      ArtKind = "MixImageV2"
	ArtKindPhysical        ArtKind = "Physical"
	ArtKindScreenshot      ArtKind = "Screenshot"
	ArtKindTitleScreen     ArtKind = "TitleScreen"
	ArtKindMarquee         ArtKind = "Marquee"
	ArtKindLogo            ArtKind = "Logo"
	ArtKindBezel           ArtKind = "Bezel"
	ArtKindVideo           ArtKind = "Video"
	ArtKindVideoNormalized ArtKind = "VideoNormalized"
	ArtKindFanart          ArtKind = "Fanart"
)

type ArtworkJob struct {
	GameName     string
	FileNameBase string
	FileName     string
	URL          string
	FallbackURL  string
	Kind         ArtKind
	IsImage      bool
	IsPrimary    bool
	IsCompleted  bool
}
