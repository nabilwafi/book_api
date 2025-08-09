package repository

import (
	"errors"
	"testing"
	"time"

	"github.com/nabil/go_book_api/internal/model"
	"github.com/nabil/go_book_api/internal/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type UserRepositoryTestSuite struct {
	suite.Suite
	repo *mockUserRepository
}

type mockUserRepository struct {
	users map[string]*model.User
}

func (m *mockUserRepository) Create(user *model.User) error {
	// Check for duplicate email
	for _, existingUser := range m.users {
		if existingUser.Email == user.Email {
			return errors.New("email already exists")
		}
	}
	
	// Generate ID and set timestamps
	user.ID = "generated-id-" + user.Email
	user.CreatedAt = time.Now()
	user.UpdatedAt = user.CreatedAt
	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepository) FindByEmail(email string) (*model.User, error) {
	for _, user := range m.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, nil
}

func (m *mockUserRepository) FindByID(id string) (*model.User, error) {
	user, exists := m.users[id]
	if !exists {
		return nil, nil
	}
	return user, nil
}



func (suite *UserRepositoryTestSuite) SetupTest() {
	suite.repo = &mockUserRepository{
		users: make(map[string]*model.User),
	}
}

func (suite *UserRepositoryTestSuite) TestCreate_Success() {
	// Arrange
	user := testutils.CreateTestUser()
	user.ID = "" // ID should be generated

	// Act
	err := suite.repo.Create(user)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotEmpty(suite.T(), user.ID)
	assert.NotZero(suite.T(), user.CreatedAt)
	assert.NotZero(suite.T(), user.UpdatedAt)
	assert.Equal(suite.T(), user.CreatedAt, user.UpdatedAt)

	// Verify user is stored
	storedUser, exists := suite.repo.users[user.ID]
	assert.True(suite.T(), exists)
	assert.Equal(suite.T(), user, storedUser)
}

func (suite *UserRepositoryTestSuite) TestCreate_DuplicateEmail() {
	// Arrange
	user1 := testutils.CreateTestUser()
	user1.Email = "duplicate@example.com"
	suite.repo.Create(user1)

	user2 := testutils.CreateTestUser()
	user2.Email = "duplicate@example.com"
	user2.ID = ""

	// Act
	err := suite.repo.Create(user2)

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "email already exists")
}

func (suite *UserRepositoryTestSuite) TestFindByEmail_Success() {
	// Arrange
	user := testutils.CreateTestUser()
	suite.repo.users[user.ID] = user

	// Act
	foundUser, err := suite.repo.FindByEmail(user.Email)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), foundUser)
	assert.Equal(suite.T(), user.Email, foundUser.Email)
	assert.Equal(suite.T(), user.ID, foundUser.ID)
}

func (suite *UserRepositoryTestSuite) TestFindByEmail_NotFound() {
	// Act
	foundUser, err := suite.repo.FindByEmail("nonexistent@example.com")

	// Assert
	assert.NoError(suite.T(), err)
	assert.Nil(suite.T(), foundUser)
}

func (suite *UserRepositoryTestSuite) TestFindByID_Success() {
	// Arrange
	user := testutils.CreateTestUser()
	suite.repo.users[user.ID] = user

	// Act
	foundUser, err := suite.repo.FindByID(user.ID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), foundUser)
	assert.Equal(suite.T(), user.ID, foundUser.ID)
	assert.Equal(suite.T(), user.Email, foundUser.Email)
}

func (suite *UserRepositoryTestSuite) TestFindByID_NotFound() {
	// Act
	foundUser, err := suite.repo.FindByID("nonexistent-id")

	// Assert
	assert.NoError(suite.T(), err)
	assert.Nil(suite.T(), foundUser)
}



func TestUserRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(UserRepositoryTestSuite))
}