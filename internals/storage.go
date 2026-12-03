package storage

import "database/sql"

type Storage struct{
	URL
}

type URL interface{
	Short(url string)string
	Get(code string)string
	Stats(code string)Stats
}

type URL_Details struct{
	db *sql.DB
}

type Stats struct{
	NumberOfClick int
	OriginalUrl string
	CreatedAt string
}

func NewStorage(db *sql.DB)*Storage{
	return &Storage{
		URL : &URL_Details{
			db : db,
		},
	}
}

func (url *URL_Details) Short(urlString string) string{
	return ""
}
func (url *URL_Details) Get(code string) string{
	return ""
}
func (url *URL_Details) Stats(code string) Stats{
	return Stats{
		NumberOfClick: 0,
		OriginalUrl: "",
		CreatedAt: "",
	}
}