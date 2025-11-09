package link

import (
	res "advance/pkg/resp"
	"advance/pkg/resp/request"
	"log"
	"net/http"
)

func (handler *LinkHandler) Create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := request.HandleBody[LinkCreateRequest](&w, r)
		if err != nil {
			return
		}
		link := NewLink(body.Url)
		for {
			isLinkExist := handler.LinkRepository.IsLinkExist(link.Hash)
			if isLinkExist {
				log.Println("DUPLICATE")
				link = NewLink(body.Url)
			} else {
				break
			}
		}
		createdLink, err := handler.LinkRepository.Create(link)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		res.JsonResponse(w, createdLink, http.StatusCreated)
	}
}