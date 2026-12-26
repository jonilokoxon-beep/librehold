package httpapi

import (
	"net/http"

	"librehold/internal/app"
)

func (a *api) chat(w http.ResponseWriter, r *http.Request, acct *app.Account) {
	a.inWorld(w, r, func(wid int64) (any, error) { return a.svc.AllianceChat(r.Context(), acct, wid) })
}

func (a *api) sendChat(w http.ResponseWriter, r *http.Request, acct *app.Account) {
	a.inWorld(w, r, func(wid int64) (any, error) {
		var in struct {
			Text string `json:"text"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return nil, a.svc.SendAllianceChat(r.Context(), acct, wid, in.Text)
	})
}

func (a *api) deleteChat(w http.ResponseWriter, r *http.Request, acct *app.Account) {
	a.inWorld(w, r, func(wid int64) (any, error) {
		id, err := pathID(r, "id")
		if err != nil {
			return nil, err
		}
		return nil, a.svc.DeleteAllianceChat(r.Context(), acct, wid, id)
	})
}

func (a *api) reportChat(w http.ResponseWriter, r *http.Request, acct *app.Account) {
	a.inWorld(w, r, func(wid int64) (any, error) {
		id, err := pathID(r, "id")
		if err != nil {
			return nil, err
		}
		return nil, a.svc.ReportAllianceChat(r.Context(), acct, wid, id)
	})
}

func (a *api) removeReportedChat(w http.ResponseWriter, r *http.Request, acct *app.Account) {
	id, err := pathID(r, "id")
	if err == nil {
		err = a.svc.RemoveReportedChat(r.Context(), acct, id)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
