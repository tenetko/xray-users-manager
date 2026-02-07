/* Package users handles the users.yaml file - a single point of truth for Xray users */
package users

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/google/uuid"
)

type User struct {
	Name string `json:"name"`
	UUID string `json:"uuid"`
}

type UsersConfig struct {
	Users []User `json:"users"`
}

func GetUsersConfig() (*UsersConfig, error) {
	var usersConfig UsersConfig

	file, err := os.ReadFile(os.Getenv("USERS_FILE"))
	if err != nil {
		return nil, err
	}
	err = yaml.Unmarshal(file, &usersConfig)
	if err != nil {
		return nil, err
	}

	return &usersConfig, nil
}

func (u *UsersConfig) ShowExistingUsers() {
	fmt.Println("Existing users:")

	for _, user := range u.Users {
		fmt.Printf("\t%s\t\t%s\n", user.Name, user.UUID)
	}
}

func (u *UsersConfig) GetExistingUserNames() map[string]struct{} {
	existingUserNames := make(map[string]struct{}, len(u.Users))
	for _, user := range u.Users {
		existingUserNames[user.Name] = struct{}{}
	}

	return existingUserNames
}

func (u *UsersConfig) AddNewUsers(providedUserNames []string) ([]string, error) {
	newUserNames := u.GetNewUserNames(providedUserNames)

	for _, newUser := range newUserNames {
		err := u.AddNewUser(newUser)
		if err != nil {
			return nil, err
		}
	}

	return newUserNames, nil
}

func (u *UsersConfig) GetNewUserNames(providedUserNames []string) []string {
	var newUserNames []string
	existingUserNames := u.GetExistingUserNames()

	for _, providedUserName := range providedUserNames {
		providedUserName := strings.ToLower(providedUserName)
		if _, exists := existingUserNames[providedUserName]; exists {
			fmt.Printf("Warning: user '%s' already exists\n", providedUserName)
			continue
		}

		newUserNames = append(newUserNames, providedUserName)
	}

	return newUserNames
}

func (u *UsersConfig) AddNewUser(newUserName string) error {
	uuid, err := uuid.NewRandom()
	if err != nil {
		return err
	}

	u.Users = append(u.Users, User{
		Name: newUserName,
		UUID: uuid.String(),
	})

	fmt.Printf("User '%s' has been added\n", newUserName)

	return nil
}

func (u *UsersConfig) DeleteUsers(providedUserNames []string) map[string]struct{} {
	existingUserNames := u.GetExistingUserNames()
	userNamesToDelete := make(map[string]struct{}, len(providedUserNames))
	var newUsers []User

	for _, providedUserName := range providedUserNames {
		providedUserName = strings.ToLower(providedUserName)
		if _, exists := existingUserNames[providedUserName]; !exists {
			fmt.Printf("Warning: user '%s' does not exist\n", providedUserName)
			continue
		}
		userNamesToDelete[providedUserName] = struct{}{}
	}

	for _, user := range u.Users {
		if _, exists := userNamesToDelete[user.Name]; !exists {
			newUsers = append(newUsers, user)
		}
	}

	u.Users = newUsers

	for userName := range userNamesToDelete {
		fmt.Printf("User '%s' has been deleted\n", userName)
	}

	return userNamesToDelete
}

func (u *UsersConfig) WriteUserNamesToConfigFile() error {
	updatedYamlBytes, err := yaml.MarshalWithOptions(&u, yaml.IndentSequence(true))
	if err != nil {
		return err
	}

	err = os.WriteFile(os.Getenv("USERS_FILE"), updatedYamlBytes, 0o644)
	if err != nil {
		return err
	}

	return nil
}

func (u *UsersConfig) GenerateConnectionString(userName string) {
	for _, user := range u.Users {
		if user.Name == userName {
			q := url.Values{}

			q.Set("encryption", "none")
			q.Set("security", "reality")
			q.Set("flow", "xtls-rprx-vision")
			q.Set("sni", os.Getenv("SNI_URL"))
			q.Set("fp", os.Getenv("CLIENT_FINGERPRINT"))
			q.Set("pbk", os.Getenv("PUBLIC_KEY"))
			q.Set("sid", os.Getenv("SHORT_ID"))
			q.Set("type", "tcp")

			u := url.URL{
				Scheme:   "vless",
				User:     url.User(user.UUID),
				Host:     net.JoinHostPort(os.Getenv("VPN_IP"), os.Getenv("VPN_PORT")),
				RawQuery: q.Encode(),
				Fragment: os.Getenv("VPN_NAME"),
			}

			fmt.Println(u.String())

			return
		}
	}

	fmt.Printf("User '%s' does not exist\n", userName)
}
