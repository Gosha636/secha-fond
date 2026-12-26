// Пакет endpoint описывает HTTP-эндпоинты внешних провайдеров.
package endpoint

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type Name string

type Endpoint struct {
	Method string
	Path   string
}

func (e Endpoint) Validate() error {
	if !isHTTPMethod(e.Method) {
		return fmt.Errorf("метод [%s] не распознан", e.Method)
	}
	if strings.TrimSpace(e.Path) == "" {
		return errors.New("путь не может быть пустым")
	}

	return nil
}

func (e Endpoint) URL(host string) string {
	return strings.TrimRight(host, "/") + "/" + strings.TrimLeft(e.Path, "/")
}

type Endpoints map[Name]Endpoint

func (e Endpoints) MustGet(name Name) Endpoint {
	ep, ok := e[name]
	if !ok {
		panic(fmt.Sprintf("эндпоинт %q не найден", name))
	}

	return ep
}

func (e Endpoints) Validate(required []Name) error {
	allowed := make(map[Name]bool, len(required))

	for _, name := range required {
		allowed[name] = true

		ep, ok := e[name]
		if !ok {
			return fmt.Errorf("в конфиге отсутствует эндпоинт %q", name)
		}
		if err := ep.Validate(); err != nil {
			return fmt.Errorf("эндпоинт %q: %w", name, err)
		}
	}

	for name := range e {
		if !allowed[name] {
			return fmt.Errorf("лишний эндпоинт в конфиге: %q", name)
		}
	}

	return nil
}

func isHTTPMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
		http.MethodPatch, http.MethodDelete, http.MethodConnect,
		http.MethodOptions, http.MethodTrace:
		return true
	default:
		return false
	}
}
