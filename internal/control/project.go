package control

import (
	"net/http"
	"strings"

	"github.com/PhongFeng/Smitharness/internal/protocol"
)

func (a *API) projects(w http.ResponseWriter, r *http.Request) {
	list, err := a.store.Projects(r.Context(), r.PathValue("id"))
	response(w, http.StatusOK, list, err)
}

func (a *API) createProject(w http.ResponseWriter, r *http.Request) {
	var raw struct {
		protocol.ProjectInput
		Engine string `json:"engine,omitempty"`
	}
	if !read(w, r, &raw) {
		return
	}
	input := raw.ProjectInput
	input.Name = strings.TrimSpace(input.Name)
	if !idPattern.MatchString(r.PathValue("id")) || !slugPattern.MatchString(input.ID) ||
		!validText(input.Name, 120) {
		problem(w, http.StatusBadRequest, "请输入有效的项目名称和标识")
		return
	}
	err := a.store.RequestProject(r.Context(), r.PathValue("id"), input)
	response(w, http.StatusAccepted, input, err)
}

func (a *API) projectCommits(w http.ResponseWriter, r *http.Request) {
	machine, project := r.PathValue("id"), r.PathValue("project")
	if !idPattern.MatchString(machine) || !slugPattern.MatchString(project) {
		problem(w, http.StatusBadRequest, "Invalid project")
		return
	}
	commits, err := a.store.ProjectCommits(r.Context(), machine, project)
	response(w, http.StatusOK, commits, err)
}
