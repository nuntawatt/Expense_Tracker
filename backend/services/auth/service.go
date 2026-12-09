package auth

import (
    "context"
    "errors"
    "fmt"
    "strings"

    "expense-tracker/models"
    appjwt "expense-tracker/pkg/jwt"
	"github.com/jackc/pgx/v5/pgconn"

    "golang.org/x/crypto/bcrypt"
    "gorm.io/gorm"
)

var (
    ErrAlreadyExists = errors.New("email already exists")
    ErrInvalid       = errors.New("invalid email or password")
)

const defaultProfileURL = "https://i.pinimg.com/1200x/81/8b/7e/818b7e92210d0afdbbb2f1f84247e1c4.jpg"

type Service struct {
    db        *gorm.DB
    jwtSecret string
}

func NewService(db *gorm.DB, jwtSecret string) *Service {
    return &Service{
        db:        db,
        jwtSecret: jwtSecret,
    }
}

func (s *Service) Signup(
    ctx context.Context,
    req SignupRequest,
) (*SignupResponse, error) {

    email := strings.ToLower(strings.TrimSpace(req.Email))
    username := strings.TrimSpace(req.Username)

    var existingUser models.User

    err := s.db.WithContext(ctx).
        Where("email = ?", email).
        First(&existingUser).Error

    if err == nil {
        return nil, ErrAlreadyExists
    }

	// ถ้าไม่ใช่ Error ที่ไม่พบข้อมูล อาจจะเกิด db error ขึ้น
    if !errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, fmt.Errorf("find user by email: %w", err)
    }

    hashedPassword, err := bcrypt.GenerateFromPassword(
        []byte(req.Password),
        bcrypt.DefaultCost,
    )
    if err != nil {
        return nil, fmt.Errorf("hash password: %w", err)
    }

    profileURL := defaultProfileURL

    user := &models.User{
        Name:         username,
        Email:        email,
        PasswordHash: string(hashedPassword),
        ProfileURL:   &profileURL,
        Role:         models.RoleUser,
    }

    if err := s.db.WithContext(ctx).Create(user).Error; err != nil {
		if isDuplicateEmail(err) {
			return nil, ErrAlreadyExists
		}
        return nil, fmt.Errorf("create user: %w", err)
    }

    token, err := appjwt.GenerateToken(user.ID.String(), s.jwtSecret)
    if err != nil {
        return nil, fmt.Errorf("generate token: %w", err)
    }

    return &SignupResponse{
        User: SignupUserResponse{
            ID:         user.ID.String(),
            Name:       user.Name,
            Email:      user.Email,
            ProfileURL: user.ProfileURL,
            Role:       user.Role,
        },
        Token: token,
    }, nil
}

func (s *Service) Signin(
    ctx context.Context,
    req SigninRequest,
) (*SigninResponse, error) {

    email := strings.ToLower(strings.TrimSpace(req.Email))

    var user models.User

    err := s.db.WithContext(ctx).
        Where("email = ?", email).
        First(&user).Error

    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, ErrInvalid
    }

    if err != nil {
        return nil, fmt.Errorf("find user by email: %w", err)
    }

    if err := bcrypt.CompareHashAndPassword(
        []byte(user.PasswordHash),
        []byte(req.Password),
    ); err != nil {
        return nil, ErrInvalid
    }

    token, err := appjwt.GenerateToken(user.ID.String(), s.jwtSecret)
    if err != nil {
        return nil, fmt.Errorf("generate token: %w", err)
    }

    return &SigninResponse{
        User: SignupUserResponse{
            ID:         user.ID.String(),
            Name:       user.Name,
            Email:      user.Email,
            ProfileURL: user.ProfileURL,
            Role:       user.Role,
        },
        Token: token,
    }, nil
}

// check if  the error is a duplicate email
func isDuplicateEmail(err error) bool {
    var pgErr *pgconn.PgError

    if errors.As(err, &pgErr) {
        return pgErr.Code == "23505" &&
            pgErr.ConstraintName == "uq_users_email_active"
    }

    return false
}
