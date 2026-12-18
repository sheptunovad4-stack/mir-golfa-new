package parser

import (
	"errors"

	"github.com/PuerkitoBio/goquery"
)

func ParseBelarus(doc *goquery.Document) ([]Tournament, error) {
	// TODO: найди карточку соревнования в HTML InGolf и вытащи название, дату,
	// площадку и дисциплину. Оставь только гольф. Для дат используй ParseDates,
	// для сборки записи — item, а перед возвратом передай список в checked.
	return nil, errors.New("ingolf: разбор календаря предстоит реализовать")
}
