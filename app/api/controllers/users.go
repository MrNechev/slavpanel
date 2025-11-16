package controller

import (
	"fmt"
	"net/http"
	"slavpanel/app/api/models"
	"slavpanel/app/foundation/errpkg"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

func (c Controller) Signup(ctx *gin.Context) {
	var body models.User
	body.Username = ctx.PostForm("username")
	body.Email = ctx.PostForm("email")
	body.Password = ctx.PostForm("password")

	usernameExists, emailExists, bothExist, err := c.DB.UserExists(body.Email, body.Username)
	if err != nil {
		logrus.Errorln(errpkg.Wrap(err, "UsersController - Signup"))
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal Server Error",
		})
		return
	}

	var displayMsg string
	if bothExist {
		displayMsg = "User already exists"
	} else if usernameExists {
		displayMsg = "Username is taken"
	} else if emailExists {
		displayMsg = "Email is taken"
	} else {
		hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), 10)
		if err != nil {
			logrus.Errorln()
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "failed to hash password",
			})
			return
		}

		err = c.DB.CreateUserRecord(body, hash)
		if err != nil {
			logrus.Errorln(errpkg.WrapWithContext(err, "UsersController - Signup", "creating user in db"))
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "internal server error",
			})
			return
		}

		ctx.HTML(http.StatusOK, "signup", gin.H{"DisplayMsg": "User created successfully"})
		return
	}

	ctx.HTML(http.StatusOK, "signup", gin.H{"DisplayMsg": displayMsg})

}

func (c Controller) Login(ctx *gin.Context) {

	fmt.Println("im in login")
	userProvidedEmail := ctx.PostForm("email")
	userProvidedPassword := ctx.PostForm("password")

	user, err := c.DB.CheckEmailAndFetchPass(userProvidedEmail)
	if err != nil {
		if error.Error(err) == "no such email" {
			ctx.HTML(http.StatusBadRequest, "login", gin.H{"DisplayMsg": "User with this email does not exist"})
			return
		}
		logrus.Errorln(errpkg.WrapWithContext(err, "UsersController - Login", "checking if user exists"))
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
		return
	}
	fmt.Println("after user")

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(userProvidedPassword))
	if err != nil {
		logrus.Errorln(errpkg.WrapWithContext(err, "UsersController - Login", "comparing hash and pass"))
		ctx.HTML(http.StatusBadRequest, "login", gin.H{
			"error": "Invalid password",
		})
		return
	}

	fmt.Println("after password check")
	session := sessions.Default(ctx)
	session.Set("user_id", user.ID)
	session.Set("is_admin", user.IsAdmin)
	session.Save()

	ctx.Redirect(http.StatusMovedPermanently, "")

}

func (c Controller) Logout(ctx *gin.Context) {
	session := sessions.Default(ctx)
	session.Clear() // Clear the session
	session.Save()
	ctx.Redirect(http.StatusSeeOther, "/login")
}
