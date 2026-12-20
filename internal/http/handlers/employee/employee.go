package employee

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/manishmdrdev/employee_project/internal/storage"
	"github.com/manishmdrdev/employee_project/internal/types"
	"github.com/manishmdrdev/employee_project/internal/utils/response"
)

// 従業員を新規作成するHTTPハンドラーを返す関数
// Returns an HTTP handler that create a new employee
func New(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 処理開始ログを出力する(Log the start of the process)
		slog.Info("Creating a employees info")

		// リクエストの内容を受け取るための変数(Variable to hold the request data)
		var employee types.Employee

		err := json.NewDecoder(r.Body).Decode(&employee)
		if errors.Is(err, io.EOF) {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		// request validation
		if err := validator.New().Struct(employee); err != nil {
			validateErrs := err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadRequest, response.ValidationErrors(validateErrs))
			return
		}

		lastId, err := storage.CreateEmployee(
			employee.Name,
			employee.Email,
			employee.Age,
		)

		slog.Info("User created successfully", slog.String("userid", fmt.Sprint(lastId)))

		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, err)
			return
		}

		response.WriteJson(w, http.StatusCreated, map[string]int64{"id": lastId})
	}
}

func GetById(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		slog.Info("getting a employee", slog.String("id", id))

		intId, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}
		employee, err := storage.GetEmployeeById(intId)
		if err != nil {
			slog.Error("error getting user", slog.String("id", id))
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}
		response.WriteJson(w, http.StatusOK, employee)
	}
}
