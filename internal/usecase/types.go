package usecase

// FieldStr represents an optional patch field. Set is true when the field was
// present in the request. Value nil means an explicit null (clear the field).
type FieldStr struct {
	Set   bool
	Value *string
}

type CreateArticleInput struct {
	Title    string
	Content  string
	CoverURL *string
}

type ArticlePatch struct {
	Title    FieldStr
	Content  FieldStr
	CoverURL FieldStr
}

type ProfilePatch struct {
	FullName  FieldStr
	Position  FieldStr
	AvatarURL FieldStr
	Bio       FieldStr
}
