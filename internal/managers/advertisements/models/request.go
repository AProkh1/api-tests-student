package models

// PhotoFile содержит имя и содержимое файла для загрузки фотографии.
type PhotoFile struct {
	Name string
	Data []byte
}
