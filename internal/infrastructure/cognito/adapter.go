package cognito

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"github.com/aws/smithy-go"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/application"
)

type Adapter struct {
	client       *cognitoidentityprovider.Client
	clientID     string
	clientSecret string
	userPoolID   string
}

func New(cfg aws.Config, clientID, clientSecret, userPoolID string) *Adapter {
	return &Adapter{
		client:       cognitoidentityprovider.NewFromConfig(cfg),
		clientID:     clientID,
		clientSecret: clientSecret,
		userPoolID:   userPoolID,
	}
}

func (a *Adapter) EmailExists(ctx context.Context, email string) (bool, error) {
	_, err := a.client.AdminGetUser(ctx, &cognitoidentityprovider.AdminGetUserInput{
		UserPoolId: aws.String(a.userPoolID),
		Username:   aws.String(email),
	})
	if err == nil {
		return true, nil
	}

	var apiErr smithy.APIError
	if errors.As(err, &apiErr) && apiErr.ErrorCode() == "UserNotFoundException" {
		return false, nil
	}
	return false, fmt.Errorf("cognito check user email: %w", err)
}

func (a *Adapter) SignUp(ctx context.Context, email, password string, mysqlUserID int64) (bool, error) {
	input := &cognitoidentityprovider.SignUpInput{
		ClientId: aws.String(a.clientID),
		Password: aws.String(password),
		Username: aws.String(email),
		UserAttributes: []types.AttributeType{
			{Name: aws.String("email"), Value: aws.String(email)},
			{Name: aws.String("custom:_id"), Value: aws.String(strconv.FormatInt(mysqlUserID, 10))},
			{Name: aws.String("custom:_userType"), Value: aws.String("user-app")},
		},
	}
	if a.clientSecret != "" {
		input.SecretHash = aws.String(a.secretHash(email))
	}

	output, err := a.client.SignUp(ctx, input)
	if err != nil {
		return false, mapCognitoError("sign up", err)
	}
	return output.UserConfirmed, nil
}

func (a *Adapter) DeleteUser(ctx context.Context, username string) error {
	_, err := a.client.AdminDeleteUser(ctx, &cognitoidentityprovider.AdminDeleteUserInput{
		UserPoolId: aws.String(a.userPoolID),
		Username:   aws.String(username),
	})
	if err != nil {
		return fmt.Errorf("cognito delete user: %w", err)
	}
	return nil
}

func (a *Adapter) ConfirmSignUp(ctx context.Context, username, code string) error {
	input := &cognitoidentityprovider.ConfirmSignUpInput{
		ClientId:         aws.String(a.clientID),
		ConfirmationCode: aws.String(code),
		Username:         aws.String(username),
	}
	if a.clientSecret != "" {
		input.SecretHash = aws.String(a.secretHash(username))
	}

	if _, err := a.client.ConfirmSignUp(ctx, input); err != nil {
		return mapCognitoError("confirm sign up", err)
	}
	return nil
}

func (a *Adapter) ResendConfirmationCode(ctx context.Context, username string) (application.CodeDelivery, error) {
	input := &cognitoidentityprovider.ResendConfirmationCodeInput{
		ClientId: aws.String(a.clientID),
		Username: aws.String(username),
	}
	if a.clientSecret != "" {
		input.SecretHash = aws.String(a.secretHash(username))
	}

	output, err := a.client.ResendConfirmationCode(ctx, input)
	if err != nil {
		return application.CodeDelivery{}, mapCognitoError("resend confirmation", err)
	}

	delivery := application.CodeDelivery{}
	if output.CodeDeliveryDetails != nil {
		delivery.DeliveryMedium = string(output.CodeDeliveryDetails.DeliveryMedium)
		if output.CodeDeliveryDetails.Destination != nil {
			delivery.Destination = *output.CodeDeliveryDetails.Destination
		}
	}
	return delivery, nil
}

func (a *Adapter) Login(ctx context.Context, username, password string) (application.Tokens, error) {
	authParameters := map[string]string{
		"USERNAME": username,
		"PASSWORD": password,
	}
	if a.clientSecret != "" {
		authParameters["SECRET_HASH"] = a.secretHash(username)
	}

	output, err := a.client.InitiateAuth(ctx, &cognitoidentityprovider.InitiateAuthInput{
		AuthFlow:       types.AuthFlowTypeUserPasswordAuth,
		ClientId:       aws.String(a.clientID),
		AuthParameters: authParameters,
	})
	if err != nil {
		return application.Tokens{}, mapCognitoError("login", err)
	}
	if output.AuthenticationResult == nil || output.AuthenticationResult.AccessToken == nil {
		return application.Tokens{}, fmt.Errorf("login: Cognito did not return an access token")
	}

	result := output.AuthenticationResult
	tokens := application.Tokens{
		AccessToken: aws.ToString(result.AccessToken),
		TokenType:   aws.ToString(result.TokenType),
	}
	if result.IdToken != nil {
		tokens.IDToken = *result.IdToken
	}
	if result.RefreshToken != nil {
		tokens.RefreshToken = *result.RefreshToken
	}
	tokens.ExpiresIn = result.ExpiresIn
	return tokens, nil
}

func (a *Adapter) secretHash(username string) string {
	mac := hmac.New(sha256.New, []byte(a.clientSecret))
	_, _ = mac.Write([]byte(username + a.clientID))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func mapCognitoError(operation string, err error) error {
	var apiErr smithy.APIError
	if !errors.As(err, &apiErr) {
		return fmt.Errorf("cognito %s: %w", operation, err)
	}

	var mapped error
	switch apiErr.ErrorCode() {
	case "UsernameExistsException", "AliasExistsException":
		if operation == "sign up" {
			mapped = application.ErrEmailAlreadyExistsInCognito
		} else {
			mapped = application.ErrInvalidInput
		}
	case "NotAuthorizedException":
		if operation == "resend confirmation" {
			mapped = application.ErrUserAlreadyConfirmed
		} else {
			mapped = application.ErrInvalidCredentials
		}
	case "UserNotFoundException":
		if operation == "resend confirmation" {
			mapped = application.ErrUserNotFound
		} else {
			mapped = application.ErrInvalidCredentials
		}
	case "CodeDeliveryFailureException":
		mapped = application.ErrCodeDeliveryFailure
	case "UserNotConfirmedException":
		mapped = application.ErrUserNotConfirmed
	case "CodeMismatchException":
		mapped = application.ErrInvalidConfirmationCode
	case "ExpiredCodeException":
		mapped = application.ErrExpiredConfirmationCode
	case "InvalidPasswordException":
		mapped = application.ErrWeakPassword
	case "InvalidParameterException":
		mapped = application.ErrInvalidInput
	case "TooManyRequestsException", "LimitExceededException":
		mapped = application.ErrRateLimited
	default:
		return fmt.Errorf("cognito %s: %w", operation, err)
	}
	return fmt.Errorf("cognito %s: %w", operation, mapped)
}
