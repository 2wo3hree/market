package errors

const (
	NoError = iota
	InternalError
	GeneralError
)

const (
	HashPasswordError = iota + 1000
)

const (
	AuthServiceWrongPasswordErr = iota + 2000
	AuthServiceAccessTokenGenerationErr
	AuthServiceUserNotVerified
	AuthServiceVerifyErr
	AuthServiceGeneralErr = iota + 2000
	AuthServiceRefreshTokenGenerationErr
	AuthExtractFromClaimsError
	AuthGenerateHashErr
	AuthUrlParseErr
	NotifyEmailSendErr
	UserServiceCreateUserErr
	UserServiceUserAlreadyExists
	UserServiceRetrieveUserErr
	UserServiceUpdateErr
	UserServiceWrongPhoneCodeErr
	UserServiceChangePasswordErr
	UserServiceRetrieveUsersErr
	CacheServiceInternalErr
)

const (
	SearchServiceInternalError = iota + 3000
	SearchServiceProviderRequest
	GeocodeServiceInternalError
	GeocodeServiceProviderRequest
	GeocodeServiceDoProviderRequest
	CacheServiceCreateInternalError
)
