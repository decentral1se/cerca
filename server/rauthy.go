package server

import (
	"fmt"
	"net/http"

	"gomod.cblgh.org/cerca/util/eout"
)

const preferredUsernameHeader = "X-Forwarded-User-Pref-Username"

func (h RequestHandler) RauthyLoginRoute(res http.ResponseWriter, req *http.Request) {
	ed := eout.Describe("RauthyLoginRoute")
	switch req.Method {
	case "GET":
		prefUsername := req.Header.Get(preferredUsernameHeader)
		if prefUsername == "" {
			fmt.Println("missing required headers, redirecting to index")
			IndexRedirect(res, req)
			return
		}
		userid, err := h.db.RauthyGetUserId(prefUsername, h.config.Rauthy.AutoCreate)
		ed.Check(err, "retrieving user id")
		err = h.session.Save(req, res, userid)
		ed.Check(err, "saving session cookie")
		IndexRedirect(res, req)
	default:
		fmt.Println("unsupported method, redirecting to index")
		IndexRedirect(res, req)
	}
}

func (h RequestHandler) RauthyLogoutRoute(res http.ResponseWriter, req *http.Request) {
	loggedIn, _ := h.IsLoggedIn(req)
	if loggedIn {
		h.session.Delete(res, req)
	}
	IndexRedirect(res, req)
}
