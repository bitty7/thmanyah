package domain

const (
	ContentStatusDraft     = "draft"
	ContentStatusPublished = "published"
	ContentStatusFeatured  = "featured"
	ContentStatusArchived  = "archived"
)

const (
	AccessControlPublic    = "public"
	AccessControlPremium   = "premium"
	AccessControlRestricted = "restricted"
)

const (
	ApprovalStatusPending  = "pending"
	ApprovalStatusApproved = "approved"
	ApprovalStatusRejected = "rejected"
)

const (
	InteractionTypeView     = "view"
	InteractionTypeLike     = "like"
	InteractionTypeFavorite = "favorite"
	InteractionTypeShare    = "share"
	InteractionTypeRating   = "rating"
)

const (
	SourceTypeYouTube     = "youtube"
	SourceTypeApplePodcasts = "apple_podcasts"
	SourceTypeSpotify     = "spotify"
)

const (
	LanguageArabic     = "ar"
	LanguageEnglish    = "en"
	LanguageArabicEnglish = "ar-en"
)
