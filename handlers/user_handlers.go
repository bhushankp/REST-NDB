package handlers

import (
	"encoding/json"
	"net/http"
	"rest-apis/models"
	"rest-apis/utils/validator"
	"strconv"

	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

var users = []models.User{}
var nextId = 1

type UserHandler struct {
	logger *zap.Logger
}

func NewUserHandler(logger *zap.Logger) *UserHandler {
	return &UserHandler{logger: logger}
}

// CreateUser godoc
// @Summary      Create a new user
// @Description  Create user with name, email, phone and PAN
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        user  body      models.User  true  "User Data"
// @Success      201   {object}  models.User
// @Failure      400   {object}  map[string]string
// @Router       /user [post]
func (u *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {

	//w.Header().Set("Content-Type", "application/json")
	setJson(w)
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		u.logger.Error("Invalid reuqest body", zap.Error(err))
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := validator.ValidateStruct(user); err != nil {
		u.logger.Warn("Validation failed ", zap.Error(err))
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	//id := nextId
	user.Id = nextId
	nextId++
	users = append(users, user)
	u.logger.Info("User created succesfully",
		zap.Int("user_id", user.Id),
		zap.String("name", user.Name),
	)

	json.NewEncoder(w).Encode(user)
}

// GetAllUsers godoc
// @Summary      List all users
// @Description  Get all users stored in DB
// @Tags         users
// @Produce      json
// @Success      200  {array}   models.User
// @Router       /user [get]
func (u *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	//w.Header().Set("Content-Type", "application/json")
	setJson(w)
	u.logger.Info("Fetching all users", zap.Int("count", len(users)))

	json.NewEncoder(w).Encode(users)

}

// GetUserByID godoc
// @Summary      Get user by ID
// @Description  Get user details by user ID
// @Tags         users
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  models.User
// @Failure      404  {object}  map[string]string
// @Router       /user/{id} [get]
func (u *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	// w.Header().Set("Content-Type", "application/json")
	setJson(w)

	// param := mux.Vars(r)
	// id, err := strconv.Atoi(param["id"])
	// if err != nil {
	// 	log.Printf("Invalid User ID : %v", param["id"])
	// 	http.Error(w, "Invalid Request Id", http.StatusBadRequest)
	// 	return
	// }

	id, err := getIDFromRequest(w, r)
	if err != nil {
		u.logger.Error("Invalid user id", zap.Error(err))

		return
	}

	for _, user := range users {
		if user.Id == id {
			u.logger.Info("User fetched successfully", zap.Int("user_id", id))

			json.NewEncoder(w).Encode(u)
			return
		}
	}
	u.logger.Warn("User not found", zap.Int("user_id", id))

	http.Error(w, "User not found with this ID ", http.StatusNotFound)
}

// UpdateUser godoc
// @Summary      Update user
// @Description  Update user details by ID
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id    path      int        true  "User ID"
// @Param        user  body      models.User  true  "Updated User Data"
// @Success      200   {object}  models.User
// @Failure      400   {object}  map[string]string
// @Failure      404   {object}  map[string]string
// @Router       /user/{id} [put]
func (u *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {

	// w.Header().Set("Content-Type", "application/json")
	setJson(w)

	var updateUser models.User
	//id := mux.Vars(r)["id"]
	// id, err := strconv.Atoi(mux.Vars(r)["id"])
	// if err != nil {
	// 	log.Printf("Invalid User ID : %v", id)
	// 	http.Error(w, "Invalid Request Id", http.StatusBadRequest)
	// 	return
	// }

	id, err := getIDFromRequest(w, r)
	if err != nil {
		u.logger.Error("Invalid user id", zap.Error(err))

		return
	}
	if err := json.NewDecoder(r.Body).Decode(&updateUser); err != nil {
		u.logger.Error("Invalid request body", zap.Error(err))
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := validator.ValidateStruct(updateUser); err != nil {
		u.logger.Warn("Validation failed on update", zap.Error(err))

		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	for i, user := range users {
		if user.Id == id {
			// users[i].Name = updateUser.Name
			// users[i].Email = updateUser.Email
			updateUser.Id = id

			users[i] = updateUser

			u.logger.Info("User updated successfully", zap.Int("user_id", id))

			json.NewEncoder(w).Encode(users[i])
			return
		}

	}
	u.logger.Warn("User not updated (not found)", zap.Int("user_id", id))

	http.Error(w, "User not Updated", http.StatusNotFound)

}

// DeleteUser godoc
// @Summary      Delete user
// @Description  Delete user by ID
// @Tags         users
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      204  {object}  nil
// @Failure      404  {object}  map[string]string
// @Router       /user/{id} [delete]
func (u *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {

	// w.Header().Set("Content-Type", "application/json")
	setJson(w)

	//id := mux.Vars(r)["id"]
	// id, err := strconv.Atoi(mux.Vars(r)["id"])
	// if err != nil {
	// 	log.Printf("Invalid User ID : %v", id)
	// 	http.Error(w, "Invalid Request Id", http.StatusBadRequest)
	// 	return
	// }
	id, err := getIDFromRequest(w, r)
	if err != nil {
		u.logger.Error("Invalid request body", zap.Error(err))

		return
	}
	for i, user := range users {
		if user.Id == id {
			users = append(users[:i], users[i+1:]...)
			u.logger.Info("User deleted successfully", zap.Int("user_id", id))

			json.NewEncoder(w).Encode(map[string]string{"message": "User Deleted Successfully"})
			return
		}
	}

	u.logger.Warn("Delete failed, user not found", zap.Int("user_id", id))

	http.Error(w, "user not found ", http.StatusBadRequest)
}

func setJson(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "applicatoin/json")
}

func getIDFromRequest(w http.ResponseWriter, r *http.Request) (int, error) {
	paramID := mux.Vars(r)["id"]
	id, err := strconv.Atoi(paramID)
	if err != nil {
		http.Error(w, "Invalid user id ", http.StatusBadRequest)
		return 0, err
	}
	return id, nil

}

// package handlers

// import (
// 	"encoding/json"
// 	"log"
// 	"net/http"
// 	"rest-apis/models"
// 	"strconv"

// 	"github.com/gorilla/mux"
// )

// var users = []models.User{}
// var nextId = 1

// func CreateUser(w http.ResponseWriter, r *http.Request) {

// 	w.Header().Set("Content-Type", "application/json")
// 	var user models.User
// 	json.NewDecoder(r.Body).Decode(&user)

// 	id := nextId
// 	nextId++
// 	user.Id = id
// 	users = append(users, user)
// 	json.NewEncoder(w).Encode(user)
// }

// func GetUsers(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(users)

// }

// func GetUser(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	param := mux.Vars(r)
// 	id, err := strconv.Atoi(param["id"])
// 	if err != nil {
// 		log.Printf("Invalid User ID : %v", param["id"])
// 		http.Error(w, "Invalid Request Id", http.StatusBadRequest)
// 		return
// 	}

// 	for _, u := range users {
// 		if u.Id == id {
// 			json.NewEncoder(w).Encode(u)
// 			return
// 		}
// 	}
// 	http.Error(w, "User not found with this ID ", http.StatusNotFound)
// }

// func UpdateBook(w http.ResponseWriter, r *http.Request) {

// 	w.Header().Set("Content-Type", "application/json")
// 	var updateUser models.User
// 	//id := mux.Vars(r)["id"]
// 	id, err := strconv.Atoi(mux.Vars(r)["id"])
// 	if err != nil {
// 		log.Printf("Invalid User ID : %v", id)
// 		http.Error(w, "Invalid Request Id", http.StatusBadRequest)
// 		return
// 	}

// 	json.NewDecoder(r.Body).Decode(&updateUser)
// 	for i, u := range users {
// 		if u.Id == id {
// 			users[i].Name = updateUser.Name
// 			users[i].Email = updateUser.Email
// 			json.NewEncoder(w).Encode(users[i])
// 			return
// 		}

// 	}
// 	http.Error(w, "User not Updated", http.StatusNotFound)

// }

// func DeleteUser(w http.ResponseWriter, r *http.Request) {

// 	w.Header().Set("Content-Type", "application/json")
// 	//id := mux.Vars(r)["id"]
// 	id, err := strconv.Atoi(mux.Vars(r)["id"])
// 	if err != nil {
// 		log.Printf("Invalid User ID : %v", id)
// 		http.Error(w, "Invalid Request Id", http.StatusBadRequest)
// 		return
// 	}
// 	for i, user := range users {
// 		if user.Id == id {
// 			users = append(users[:i], users[i+1:]...)
// 			json.NewEncoder(w).Encode(map[string]string{"message": "User Deleted Successfully"})
// 			return
// 		}
// 	}

// 	http.Error(w, "user not found ", http.StatusBadRequest)
// }
