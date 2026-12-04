package services

import (
	"github.com/spf13/cobra"

	"github.com/appwrite/sdk-for-go/v7/account"

	"github.com/appwrite/sdk-for-cli/internal/app"
	"github.com/appwrite/sdk-for-cli/internal/query"
	"github.com/appwrite/sdk-for-cli/internal/sdk"
)

// NewAccountCommand builds the `account` command tree.
func NewAccountCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "account",
		Short: "The Account service allows you to authenticate and manage a user account.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(newAccountGetCommand())
	cmd.AddCommand(newAccountCreateCommand())
	cmd.AddCommand(newAccountListConsentsCommand())
	cmd.AddCommand(newAccountGetConsentCommand())
	cmd.AddCommand(newAccountDeleteConsentCommand())
	cmd.AddCommand(newAccountListConsentTokensCommand())
	cmd.AddCommand(newAccountGetConsentTokenCommand())
	cmd.AddCommand(newAccountDeleteConsentTokenCommand())
	cmd.AddCommand(newAccountCreateDeviceCommand())
	cmd.AddCommand(newAccountGetDeviceCommand())
	cmd.AddCommand(newAccountDeleteDeviceCommand())
	cmd.AddCommand(newAccountUpdateDeviceSessionCommand())
	cmd.AddCommand(newAccountUpdateEmailCommand())
	cmd.AddCommand(newAccountListIdentitiesCommand())
	cmd.AddCommand(newAccountDeleteIdentityCommand())
	cmd.AddCommand(newAccountListMembershipsCommand())
	cmd.AddCommand(newAccountUpdateMFACommand())
	cmd.AddCommand(newAccountCreateMfaAuthenticatorCommand())
	cmd.AddCommand(newAccountUpdateMfaAuthenticatorCommand())
	cmd.AddCommand(newAccountDeleteMfaAuthenticatorCommand())
	cmd.AddCommand(newAccountCreateMfaChallengeCommand())
	cmd.AddCommand(newAccountUpdateMfaChallengeCommand())
	cmd.AddCommand(newAccountListMfaFactorsCommand())
	cmd.AddCommand(newAccountGetMfaRecoveryCodesCommand())
	cmd.AddCommand(newAccountCreateMfaRecoveryCodesCommand())
	cmd.AddCommand(newAccountUpdateMfaRecoveryCodesCommand())
	cmd.AddCommand(newAccountUpdateNameCommand())
	cmd.AddCommand(newAccountListPasskeysCommand())
	cmd.AddCommand(newAccountCreatePasskeyCommand())
	cmd.AddCommand(newAccountGetPasskeyCommand())
	cmd.AddCommand(newAccountUpdatePasskeyCommand())
	cmd.AddCommand(newAccountDeletePasskeyCommand())
	cmd.AddCommand(newAccountUpdatePasskeyVerificationCommand())
	cmd.AddCommand(newAccountUpdatePasswordCommand())
	cmd.AddCommand(newAccountUpdatePhoneCommand())
	cmd.AddCommand(newAccountGetPrefsCommand())
	cmd.AddCommand(newAccountUpdatePrefsCommand())
	cmd.AddCommand(newAccountCreateRecoveryCommand())
	cmd.AddCommand(newAccountUpdateRecoveryCommand())
	cmd.AddCommand(newAccountCreateRecoveryOTPCommand())
	cmd.AddCommand(newAccountUpdateRecoveryOTPCommand())
	cmd.AddCommand(newAccountListSessionsCommand())
	cmd.AddCommand(newAccountDeleteSessionsCommand())
	cmd.AddCommand(newAccountCreateAnonymousSessionCommand())
	cmd.AddCommand(newAccountCreateEmailPasswordSessionCommand())
	cmd.AddCommand(newAccountCreateIdTokenSessionCommand())
	cmd.AddCommand(newAccountCreateLDAPSessionCommand())
	cmd.AddCommand(newAccountUpdateMagicURLSessionCommand())
	cmd.AddCommand(newAccountUpdatePhoneSessionCommand())
	cmd.AddCommand(newAccountCreateSessionCommand())
	cmd.AddCommand(newAccountGetSessionCommand())
	cmd.AddCommand(newAccountUpdateSessionCommand())
	cmd.AddCommand(newAccountDeleteSessionCommand())
	cmd.AddCommand(newAccountUpdateStatusCommand())
	cmd.AddCommand(newAccountCreateEmailTokenCommand())
	cmd.AddCommand(newAccountCreateMagicURLTokenCommand())
	cmd.AddCommand(newAccountCreateOAuth2TokenCommand())
	cmd.AddCommand(newAccountCreatePasskeyTokenCommand())
	cmd.AddCommand(newAccountUpdatePasskeyTokenCommand())
	cmd.AddCommand(newAccountCreatePhoneTokenCommand())
	cmd.AddCommand(newAccountCreateEmailVerificationCommand())
	cmd.AddCommand(newAccountCreateVerificationCommand())
	cmd.AddCommand(newAccountUpdateEmailVerificationCommand())
	cmd.AddCommand(newAccountUpdateVerificationCommand())
	cmd.AddCommand(newAccountCreateEmailVerificationOTPCommand())
	cmd.AddCommand(newAccountUpdateEmailVerificationOTPCommand())
	cmd.AddCommand(newAccountCreatePhoneVerificationCommand())
	cmd.AddCommand(newAccountUpdatePhoneVerificationCommand())

	return cmd
}

func newAccountGetCommand() *cobra.Command {

	cmd := &cobra.Command{
		Use:   "get",
		Short: "Get the currently logged in user.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.Get()
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	return cmd
}

func newAccountCreateCommand() *cobra.Command {
	var userId string
	var email string
	var password string
	var name string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Use this endpoint to allow a new user to register a new account in your project. After the user registration completes successfully, you can use the /account/verfication (https://appwrite.io/docs/references/cloud/client-web/account#createVerification) route to start verifying the user email address. To allow the new user to login to their new account, you need to create a new account session (https://appwrite.io/docs/references/cloud/client-web/account#createEmailSession).",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			// An unset flag must be omitted, not sent as its zero value.
			options := []account.CreateOption{}
			if cmd.Flags().Changed("name") {
				options = append(options, service.WithCreateName(name))
			}

			result, err := service.Create(userId, email, password, options...)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&userId, "user-id", "", "User ID. Choose a custom ID or generate a random ID with `ID.unique()`. Valid chars are a-z, A-Z, 0-9, period, hyphen, and underscore. Can't start with a special char. Max length is 36 chars.")
	_ = cmd.MarkFlagRequired("user-id")
	cmd.Flags().StringVar(&email, "email", "", "User email.")
	_ = cmd.MarkFlagRequired("email")
	cmd.Flags().StringVar(&password, "password", "", "New user password. Must be between 8 and 256 chars.")
	_ = cmd.MarkFlagRequired("password")
	cmd.Flags().StringVar(&name, "name", "", "User name. Max length: 128 chars.")
	return cmd
}

func newAccountListConsentsCommand() *cobra.Command {
	var queries []string
	var total bool
	var filter []string
	var where []string
	var sortAsc []string
	var sortDesc []string
	var limit int
	var offset int
	var cursorAfter string
	var cursorBefore string

	cmd := &cobra.Command{
		Use:   "list-consents",
		Short: "Get a list of the OAuth2 consents the current user has given to third-party apps.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			parsedFilter, err := query.ParseFilters(filter)
			if err != nil {
				return err
			}
			parsedWhere, err := query.ParseFilters(where)
			if err != nil {
				return err
			}

			queries, err := query.Build(query.Options{
				Queries:      queries,
				Filter:       parsedFilter,
				Where:        parsedWhere,
				SortAsc:      sortAsc,
				SortDesc:     sortDesc,
				Limit:        app.FlagInt(cmd, "limit", limit),
				Offset:       app.FlagInt(cmd, "offset", offset),
				CursorAfter:  app.FlagString(cmd, "cursor-after", cursorAfter),
				CursorBefore: app.FlagString(cmd, "cursor-before", cursorBefore),
			})
			if err != nil {
				return err
			}

			// An unset flag must be omitted, not sent as its zero value.
			options := []account.ListConsentsOption{}
			if app.AnyFlagChanged(cmd, "queries", "filter", "where", "sort-asc", "sort-desc", "limit", "offset", "cursor-after", "cursor-before", "select") {
				options = append(options, service.WithListConsentsQueries(app.StringSlice(queries)))
			}
			if cmd.Flags().Changed("total") {
				options = append(options, service.WithListConsentsTotal(total))
			}

			result, err := service.ListConsents(options...)
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringArrayVar(&queries, "queries", nil, "Array of query strings generated using the Query class provided by the SDK. Learn more about queries (https://appwrite.io/docs/queries). Maximum of 100 queries are allowed, each 4096 characters long. Repeat the flag for each value.")
	cmd.Flags().BoolVar(&total, "total", false, "When set to false, the total count returned will be 0 and will not be calculated.")
	cmd.Flags().Lookup("total").NoOptDefVal = "true"
	cmd.Flags().StringArrayVar(&filter, "filter", nil, "Filter using a simple comparison expression. Repeat for multiple filters. Supports field=value, field!=value, field>value, field>=value, field<value, and field<=value.")
	cmd.Flags().StringArrayVar(&where, "where", nil, "Deprecated. Use --filter instead. Filter using a simple comparison expression. Repeat for multiple filters.")
	cmd.Flags().StringArrayVar(&sortAsc, "sort-asc", nil, "Sort results by an attribute in ascending order. Repeat for multiple sort fields.")
	cmd.Flags().StringArrayVar(&sortDesc, "sort-desc", nil, "Sort results by an attribute in descending order. Repeat for multiple sort fields.")
	cmd.Flags().IntVar(&limit, "limit", 0, "Maximum number of results to return.")
	cmd.Flags().IntVar(&offset, "offset", 0, "Number of results to skip.")
	cmd.Flags().StringVar(&cursorAfter, "cursor-after", "", "Return results after this cursor ID.")
	cmd.Flags().StringVar(&cursorBefore, "cursor-before", "", "Return results before this cursor ID.")
	return cmd
}

func newAccountGetConsentCommand() *cobra.Command {
	var consentId string

	cmd := &cobra.Command{
		Use:   "get-consent",
		Short: "Get an OAuth2 consent the current user has given to a third-party app by its unique ID.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.GetConsent(consentId)
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&consentId, "consent-id", "", "Consent unique ID.")
	_ = cmd.MarkFlagRequired("consent-id")
	return cmd
}

func newAccountDeleteConsentCommand() *cobra.Command {
	var consentId string

	cmd := &cobra.Command{
		Use:   "delete-consent",
		Short: "Delete an OAuth2 consent by its unique ID. All token families issued under the consent are revoked, and the app must ask for consent again to regain access.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.DeleteConsent(consentId)
			if err != nil {
				return sdk.WrapMutationError("DELETE", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&consentId, "consent-id", "", "Consent unique ID.")
	_ = cmd.MarkFlagRequired("consent-id")
	return cmd
}

func newAccountListConsentTokensCommand() *cobra.Command {
	var consentId string
	var queries []string
	var total bool
	var filter []string
	var where []string
	var sortAsc []string
	var sortDesc []string
	var limit int
	var offset int
	var cursorAfter string
	var cursorBefore string

	cmd := &cobra.Command{
		Use:   "list-consent-tokens",
		Short: "Get a list of the token families issued under an OAuth2 consent. Each entry represents one authorized device or session; the token secrets themselves are never returned.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			parsedFilter, err := query.ParseFilters(filter)
			if err != nil {
				return err
			}
			parsedWhere, err := query.ParseFilters(where)
			if err != nil {
				return err
			}

			queries, err := query.Build(query.Options{
				Queries:      queries,
				Filter:       parsedFilter,
				Where:        parsedWhere,
				SortAsc:      sortAsc,
				SortDesc:     sortDesc,
				Limit:        app.FlagInt(cmd, "limit", limit),
				Offset:       app.FlagInt(cmd, "offset", offset),
				CursorAfter:  app.FlagString(cmd, "cursor-after", cursorAfter),
				CursorBefore: app.FlagString(cmd, "cursor-before", cursorBefore),
			})
			if err != nil {
				return err
			}

			// An unset flag must be omitted, not sent as its zero value.
			options := []account.ListConsentTokensOption{}
			if app.AnyFlagChanged(cmd, "queries", "filter", "where", "sort-asc", "sort-desc", "limit", "offset", "cursor-after", "cursor-before", "select") {
				options = append(options, service.WithListConsentTokensQueries(app.StringSlice(queries)))
			}
			if cmd.Flags().Changed("total") {
				options = append(options, service.WithListConsentTokensTotal(total))
			}

			result, err := service.ListConsentTokens(consentId, options...)
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&consentId, "consent-id", "", "Consent unique ID.")
	_ = cmd.MarkFlagRequired("consent-id")
	cmd.Flags().StringArrayVar(&queries, "queries", nil, "Array of query strings generated using the Query class provided by the SDK. Learn more about queries (https://appwrite.io/docs/queries). Maximum of 100 queries are allowed, each 4096 characters long. Repeat the flag for each value.")
	cmd.Flags().BoolVar(&total, "total", false, "When set to false, the total count returned will be 0 and will not be calculated.")
	cmd.Flags().Lookup("total").NoOptDefVal = "true"
	cmd.Flags().StringArrayVar(&filter, "filter", nil, "Filter using a simple comparison expression. Repeat for multiple filters. Supports field=value, field!=value, field>value, field>=value, field<value, and field<=value.")
	cmd.Flags().StringArrayVar(&where, "where", nil, "Deprecated. Use --filter instead. Filter using a simple comparison expression. Repeat for multiple filters.")
	cmd.Flags().StringArrayVar(&sortAsc, "sort-asc", nil, "Sort results by an attribute in ascending order. Repeat for multiple sort fields.")
	cmd.Flags().StringArrayVar(&sortDesc, "sort-desc", nil, "Sort results by an attribute in descending order. Repeat for multiple sort fields.")
	cmd.Flags().IntVar(&limit, "limit", 0, "Maximum number of results to return.")
	cmd.Flags().IntVar(&offset, "offset", 0, "Number of results to skip.")
	cmd.Flags().StringVar(&cursorAfter, "cursor-after", "", "Return results after this cursor ID.")
	cmd.Flags().StringVar(&cursorBefore, "cursor-before", "", "Return results before this cursor ID.")
	return cmd
}

func newAccountGetConsentTokenCommand() *cobra.Command {
	var consentId string
	var tokenId string

	cmd := &cobra.Command{
		Use:   "get-consent-token",
		Short: "Get a token family issued under an OAuth2 consent by its unique ID. The token secrets themselves are never returned.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.GetConsentToken(consentId, tokenId)
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&consentId, "consent-id", "", "Consent unique ID.")
	_ = cmd.MarkFlagRequired("consent-id")
	cmd.Flags().StringVar(&tokenId, "token-id", "", "Token unique ID.")
	_ = cmd.MarkFlagRequired("token-id")
	return cmd
}

func newAccountDeleteConsentTokenCommand() *cobra.Command {
	var consentId string
	var tokenId string

	cmd := &cobra.Command{
		Use:   "delete-consent-token",
		Short: "Delete a token family issued under an OAuth2 consent by its unique ID. The access and refresh tokens of the family stop working immediately; other token families and the consent itself are unaffected.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.DeleteConsentToken(consentId, tokenId)
			if err != nil {
				return sdk.WrapMutationError("DELETE", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&consentId, "consent-id", "", "Consent unique ID.")
	_ = cmd.MarkFlagRequired("consent-id")
	cmd.Flags().StringVar(&tokenId, "token-id", "", "Token unique ID.")
	_ = cmd.MarkFlagRequired("token-id")
	return cmd
}

func newAccountCreateDeviceCommand() *cobra.Command {

	cmd := &cobra.Command{
		Use:   "create-device",
		Short: "Create an account switching device. A device is a container, scoped to one browser or app install, that holds multiple sessions and tracks which one is active. Once a device exists, session creation endpoints attach the new session to it automatically, so a single browser can stay signed in to several accounts and switch between them. A device holds at most one session per user: signing in again as a user it already holds replaces that user's session. The device lives as long as its newest session.\n\nThe device secret is returned in a cookie. Run this on app start: if the browser already has a valid device, the existing one is returned with the same status code instead of an error, so it is always safe to call.\n\nEvery session that joins the device rotates the device secret and re-issues the cookie, so an earlier copy of the secret stops working. A client that keeps the secret itself, rather than relying on the cookie, must replace it from each session response.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.CreateDevice()
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	return cmd
}

func newAccountGetDeviceCommand() *cobra.Command {
	var deviceId string

	cmd := &cobra.Command{
		Use:   "get-device",
		Short: "Get the account switching device for the current browser, including every session it holds, the name of the user each session belongs to, and the ID of the active session. Use the string 'current' to reference the current browser's device.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.GetDevice(deviceId)
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&deviceId, "device-id", "", "Device ID. Use the string 'current' to reference the device of the current browser.")
	_ = cmd.MarkFlagRequired("device-id")
	return cmd
}

func newAccountDeleteDeviceCommand() *cobra.Command {
	var deviceId string

	cmd := &cobra.Command{
		Use:   "delete-device",
		Short: "Delete the account switching device for the current browser. Every session the device holds is signed out, each firing its own session delete event, the device is removed, and both the device and session cookies are cleared. Use the string 'current' to reference the current browser's device.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.DeleteDevice(deviceId)
			if err != nil {
				return sdk.WrapMutationError("DELETE", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&deviceId, "device-id", "", "Device ID. Use the string 'current' to reference the device of the current browser.")
	_ = cmd.MarkFlagRequired("device-id")
	return cmd
}

func newAccountUpdateDeviceSessionCommand() *cobra.Command {
	var deviceId string
	var sessionId string

	cmd := &cobra.Command{
		Use:   "update-device-session",
		Short: "Switch the active account on an account switching device to one of the sessions it holds. The chosen session becomes active and its secret is written to the browser's session cookie, so subsequent requests authenticate as that account. Use the string 'current' to reference the current browser's device.\n\nSwitching rotates the chosen session's secret. Any other holder of that session, such as a copy kept elsewhere, stops working, so a session should not be shared across devices.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdateDeviceSession(deviceId, sessionId)
			if err != nil {
				return sdk.WrapMutationError("PATCH", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&deviceId, "device-id", "", "Device ID. Use the string 'current' to reference the device of the current browser.")
	_ = cmd.MarkFlagRequired("device-id")
	cmd.Flags().StringVar(&sessionId, "session-id", "", "ID of the session, held by the device, to make active.")
	_ = cmd.MarkFlagRequired("session-id")
	return cmd
}

func newAccountUpdateEmailCommand() *cobra.Command {
	var email string
	var password string

	cmd := &cobra.Command{
		Use:   "update-email",
		Short: "Update currently logged in user account email address. After changing user address, the user confirmation status will get reset. A new confirmation email is not sent automatically however you can use the send confirmation email endpoint again to send the confirmation email. For security measures, user password is required to complete this request.\nThis endpoint can also be used to convert an anonymous account to a normal one, by passing an email address and a new password.\n",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdateEmail(email, password)
			if err != nil {
				return sdk.WrapMutationError("PATCH", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&email, "email", "", "User email.")
	_ = cmd.MarkFlagRequired("email")
	cmd.Flags().StringVar(&password, "password", "", "User password. Must be at least 8 chars.")
	_ = cmd.MarkFlagRequired("password")
	return cmd
}

func newAccountListIdentitiesCommand() *cobra.Command {
	var queries []string
	var total bool
	var filter []string
	var where []string
	var sortAsc []string
	var sortDesc []string
	var limit int
	var offset int
	var cursorAfter string
	var cursorBefore string

	cmd := &cobra.Command{
		Use:   "list-identities",
		Short: "Get the list of identities for the currently logged in user.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			parsedFilter, err := query.ParseFilters(filter)
			if err != nil {
				return err
			}
			parsedWhere, err := query.ParseFilters(where)
			if err != nil {
				return err
			}

			queries, err := query.Build(query.Options{
				Queries:      queries,
				Filter:       parsedFilter,
				Where:        parsedWhere,
				SortAsc:      sortAsc,
				SortDesc:     sortDesc,
				Limit:        app.FlagInt(cmd, "limit", limit),
				Offset:       app.FlagInt(cmd, "offset", offset),
				CursorAfter:  app.FlagString(cmd, "cursor-after", cursorAfter),
				CursorBefore: app.FlagString(cmd, "cursor-before", cursorBefore),
			})
			if err != nil {
				return err
			}

			// An unset flag must be omitted, not sent as its zero value.
			options := []account.ListIdentitiesOption{}
			if app.AnyFlagChanged(cmd, "queries", "filter", "where", "sort-asc", "sort-desc", "limit", "offset", "cursor-after", "cursor-before", "select") {
				options = append(options, service.WithListIdentitiesQueries(app.StringSlice(queries)))
			}
			if cmd.Flags().Changed("total") {
				options = append(options, service.WithListIdentitiesTotal(total))
			}

			result, err := service.ListIdentities(options...)
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringArrayVar(&queries, "queries", nil, "Array of query strings generated using the Query class provided by the SDK. Learn more about queries (https://appwrite.io/docs/queries). Maximum of 100 queries are allowed, each 4096 characters long. You may filter on the following attributes: userId, provider, providerUid, providerEmail, providerAccessTokenExpiry. Repeat the flag for each value.")
	cmd.Flags().BoolVar(&total, "total", false, "When set to false, the total count returned will be 0 and will not be calculated.")
	cmd.Flags().Lookup("total").NoOptDefVal = "true"
	cmd.Flags().StringArrayVar(&filter, "filter", nil, "Filter using a simple comparison expression. Repeat for multiple filters. Supports field=value, field!=value, field>value, field>=value, field<value, and field<=value.")
	cmd.Flags().StringArrayVar(&where, "where", nil, "Deprecated. Use --filter instead. Filter using a simple comparison expression. Repeat for multiple filters.")
	cmd.Flags().StringArrayVar(&sortAsc, "sort-asc", nil, "Sort results by an attribute in ascending order. Repeat for multiple sort fields.")
	cmd.Flags().StringArrayVar(&sortDesc, "sort-desc", nil, "Sort results by an attribute in descending order. Repeat for multiple sort fields.")
	cmd.Flags().IntVar(&limit, "limit", 0, "Maximum number of results to return.")
	cmd.Flags().IntVar(&offset, "offset", 0, "Number of results to skip.")
	cmd.Flags().StringVar(&cursorAfter, "cursor-after", "", "Return results after this cursor ID.")
	cmd.Flags().StringVar(&cursorBefore, "cursor-before", "", "Return results before this cursor ID.")
	return cmd
}

func newAccountDeleteIdentityCommand() *cobra.Command {
	var identityId string

	cmd := &cobra.Command{
		Use:   "delete-identity",
		Short: "Delete an identity by its unique ID.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.DeleteIdentity(identityId)
			if err != nil {
				return sdk.WrapMutationError("DELETE", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&identityId, "identity-id", "", "Identity ID.")
	_ = cmd.MarkFlagRequired("identity-id")
	return cmd
}

func newAccountListMembershipsCommand() *cobra.Command {
	var queries []string
	var total bool
	var filter []string
	var where []string
	var sortAsc []string
	var sortDesc []string
	var limit int
	var offset int
	var cursorAfter string
	var cursorBefore string

	cmd := &cobra.Command{
		Use:   "list-memberships",
		Short: "Get the team memberships of the currently logged in user.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			parsedFilter, err := query.ParseFilters(filter)
			if err != nil {
				return err
			}
			parsedWhere, err := query.ParseFilters(where)
			if err != nil {
				return err
			}

			queries, err := query.Build(query.Options{
				Queries:      queries,
				Filter:       parsedFilter,
				Where:        parsedWhere,
				SortAsc:      sortAsc,
				SortDesc:     sortDesc,
				Limit:        app.FlagInt(cmd, "limit", limit),
				Offset:       app.FlagInt(cmd, "offset", offset),
				CursorAfter:  app.FlagString(cmd, "cursor-after", cursorAfter),
				CursorBefore: app.FlagString(cmd, "cursor-before", cursorBefore),
			})
			if err != nil {
				return err
			}

			// An unset flag must be omitted, not sent as its zero value.
			options := []account.ListMembershipsOption{}
			if app.AnyFlagChanged(cmd, "queries", "filter", "where", "sort-asc", "sort-desc", "limit", "offset", "cursor-after", "cursor-before", "select") {
				options = append(options, service.WithListMembershipsQueries(app.StringSlice(queries)))
			}
			if cmd.Flags().Changed("total") {
				options = append(options, service.WithListMembershipsTotal(total))
			}

			result, err := service.ListMemberships(options...)
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringArrayVar(&queries, "queries", nil, "Array of query strings generated using the Query class provided by the SDK. Learn more about queries (https://appwrite.io/docs/queries). Maximum of 100 queries are allowed, each 4096 characters long. You may filter on the following attributes: userId, teamId, invited, joined, confirm, roles. Repeat the flag for each value.")
	cmd.Flags().BoolVar(&total, "total", false, "When set to false, the total count returned will be 0 and will not be calculated.")
	cmd.Flags().Lookup("total").NoOptDefVal = "true"
	cmd.Flags().StringArrayVar(&filter, "filter", nil, "Filter using a simple comparison expression. Repeat for multiple filters. Supports field=value, field!=value, field>value, field>=value, field<value, and field<=value.")
	cmd.Flags().StringArrayVar(&where, "where", nil, "Deprecated. Use --filter instead. Filter using a simple comparison expression. Repeat for multiple filters.")
	cmd.Flags().StringArrayVar(&sortAsc, "sort-asc", nil, "Sort results by an attribute in ascending order. Repeat for multiple sort fields.")
	cmd.Flags().StringArrayVar(&sortDesc, "sort-desc", nil, "Sort results by an attribute in descending order. Repeat for multiple sort fields.")
	cmd.Flags().IntVar(&limit, "limit", 0, "Maximum number of results to return.")
	cmd.Flags().IntVar(&offset, "offset", 0, "Number of results to skip.")
	cmd.Flags().StringVar(&cursorAfter, "cursor-after", "", "Return results after this cursor ID.")
	cmd.Flags().StringVar(&cursorBefore, "cursor-before", "", "Return results before this cursor ID.")
	return cmd
}

func newAccountUpdateMFACommand() *cobra.Command {
	var mfa bool

	cmd := &cobra.Command{
		Use:   "update-mfa",
		Short: "Enable or disable MFA on an account.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdateMFA(mfa)
			if err != nil {
				return sdk.WrapMutationError("PATCH", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().BoolVar(&mfa, "mfa", false, "Enable or disable MFA.")
	_ = cmd.MarkFlagRequired("mfa")
	return cmd
}

func newAccountCreateMfaAuthenticatorCommand() *cobra.Command {
	var typeArg string

	cmd := &cobra.Command{
		Use:   "create-mfa-authenticator",
		Short: "Add an authenticator app to be used as an MFA factor. Verify the authenticator using the verify authenticator method.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.CreateMfaAuthenticator(typeArg)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&typeArg, "type", "", "Type of authenticator. Must be `totp`")
	_ = cmd.MarkFlagRequired("type")
	return cmd
}

func newAccountUpdateMfaAuthenticatorCommand() *cobra.Command {
	var typeArg string
	var otp string

	cmd := &cobra.Command{
		Use:   "update-mfa-authenticator",
		Short: "Verify an authenticator app after adding it using the add authenticator method.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdateMfaAuthenticator(typeArg, otp)
			if err != nil {
				return sdk.WrapMutationError("PUT", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&typeArg, "type", "", "Type of authenticator.")
	_ = cmd.MarkFlagRequired("type")
	cmd.Flags().StringVar(&otp, "otp", "", "Valid verification token.")
	_ = cmd.MarkFlagRequired("otp")
	return cmd
}

func newAccountDeleteMfaAuthenticatorCommand() *cobra.Command {
	var typeArg string

	cmd := &cobra.Command{
		Use:   "delete-mfa-authenticator",
		Short: "Delete an authenticator for a user by ID.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.DeleteMfaAuthenticator(typeArg)
			if err != nil {
				return sdk.WrapMutationError("DELETE", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&typeArg, "type", "", "Type of authenticator.")
	_ = cmd.MarkFlagRequired("type")
	return cmd
}

func newAccountCreateMfaChallengeCommand() *cobra.Command {
	var factor string

	cmd := &cobra.Command{
		Use:   "create-mfa-challenge",
		Short: "Begin the process of MFA verification after sign-in. Finish the flow with updateMfaChallenge method.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.CreateMfaChallenge(factor)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&factor, "factor", "", "Factor used for verification. Must be one of following: `email`, `phone`, `totp`, `recoveryCode`, `custom`.")
	_ = cmd.MarkFlagRequired("factor")
	return cmd
}

func newAccountUpdateMfaChallengeCommand() *cobra.Command {
	var challengeId string
	var otp string

	cmd := &cobra.Command{
		Use:   "update-mfa-challenge",
		Short: "Complete the MFA challenge by providing the one-time password. Finish the process of MFA verification by providing the one-time password. To begin the flow, use createMfaChallenge method.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdateMfaChallenge(challengeId, otp)
			if err != nil {
				return sdk.WrapMutationError("PUT", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&challengeId, "challenge-id", "", "ID of the challenge.")
	_ = cmd.MarkFlagRequired("challenge-id")
	cmd.Flags().StringVar(&otp, "otp", "", "Valid verification token.")
	_ = cmd.MarkFlagRequired("otp")
	return cmd
}

func newAccountListMfaFactorsCommand() *cobra.Command {

	cmd := &cobra.Command{
		Use:   "list-mfa-factors",
		Short: "List the factors available on the account to be used as a MFA challange.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.ListMfaFactors()
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	return cmd
}

func newAccountGetMfaRecoveryCodesCommand() *cobra.Command {

	cmd := &cobra.Command{
		Use:   "get-mfa-recovery-codes",
		Short: "Get recovery codes that can be used as backup for MFA flow. Before getting codes, they must be generated using createMfaRecoveryCodes method. An OTP challenge is required to read recovery codes.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.GetMfaRecoveryCodes()
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	return cmd
}

func newAccountCreateMfaRecoveryCodesCommand() *cobra.Command {

	cmd := &cobra.Command{
		Use:   "create-mfa-recovery-codes",
		Short: "Generate recovery codes as backup for MFA flow. It's recommended to generate and show them immediately after the user successfully adds their authenticator. Once MFA is enabled on the account, a recent MFA challenge is required to generate them. Recovery codes can be used as a MFA verification type in createMfaChallenge method.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.CreateMfaRecoveryCodes()
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	return cmd
}

func newAccountUpdateMfaRecoveryCodesCommand() *cobra.Command {

	cmd := &cobra.Command{
		Use:   "update-mfa-recovery-codes",
		Short: "Regenerate recovery codes that can be used as backup for MFA flow. Before regenerating codes, they must be first generated using createMfaRecoveryCodes method. An OTP challenge is required to regenreate recovery codes.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdateMfaRecoveryCodes()
			if err != nil {
				return sdk.WrapMutationError("PATCH", err)
			}

			return app.Render(result)
		},
	}

	return cmd
}

func newAccountUpdateNameCommand() *cobra.Command {
	var name string

	cmd := &cobra.Command{
		Use:   "update-name",
		Short: "Update currently logged in user account name.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdateName(name)
			if err != nil {
				return sdk.WrapMutationError("PATCH", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "User name. Max length: 128 chars.")
	_ = cmd.MarkFlagRequired("name")
	return cmd
}

func newAccountListPasskeysCommand() *cobra.Command {
	var queries []string
	var total bool
	var filter []string
	var where []string
	var sortAsc []string
	var sortDesc []string
	var limit int
	var offset int
	var cursorAfter string
	var cursorBefore string

	cmd := &cobra.Command{
		Use:   "list-passkeys",
		Short: "Get the list of verified passkeys registered by the currently logged in user.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			parsedFilter, err := query.ParseFilters(filter)
			if err != nil {
				return err
			}
			parsedWhere, err := query.ParseFilters(where)
			if err != nil {
				return err
			}

			queries, err := query.Build(query.Options{
				Queries:      queries,
				Filter:       parsedFilter,
				Where:        parsedWhere,
				SortAsc:      sortAsc,
				SortDesc:     sortDesc,
				Limit:        app.FlagInt(cmd, "limit", limit),
				Offset:       app.FlagInt(cmd, "offset", offset),
				CursorAfter:  app.FlagString(cmd, "cursor-after", cursorAfter),
				CursorBefore: app.FlagString(cmd, "cursor-before", cursorBefore),
			})
			if err != nil {
				return err
			}

			// An unset flag must be omitted, not sent as its zero value.
			options := []account.ListPasskeysOption{}
			if app.AnyFlagChanged(cmd, "queries", "filter", "where", "sort-asc", "sort-desc", "limit", "offset", "cursor-after", "cursor-before", "select") {
				options = append(options, service.WithListPasskeysQueries(app.StringSlice(queries)))
			}
			if cmd.Flags().Changed("total") {
				options = append(options, service.WithListPasskeysTotal(total))
			}

			result, err := service.ListPasskeys(options...)
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringArrayVar(&queries, "queries", nil, "Array of query strings generated using the Query class provided by the SDK. Learn more about queries (https://appwrite.io/docs/queries). Maximum of 100 queries are allowed, each 4096 characters long. You may filter and order on the following attributes: $id, $createdAt, $updatedAt, name, accessedAt. Repeat the flag for each value.")
	cmd.Flags().BoolVar(&total, "total", false, "When set to false, the total count returned will be 0 and will not be calculated.")
	cmd.Flags().Lookup("total").NoOptDefVal = "true"
	cmd.Flags().StringArrayVar(&filter, "filter", nil, "Filter using a simple comparison expression. Repeat for multiple filters. Supports field=value, field!=value, field>value, field>=value, field<value, and field<=value.")
	cmd.Flags().StringArrayVar(&where, "where", nil, "Deprecated. Use --filter instead. Filter using a simple comparison expression. Repeat for multiple filters.")
	cmd.Flags().StringArrayVar(&sortAsc, "sort-asc", nil, "Sort results by an attribute in ascending order. Repeat for multiple sort fields.")
	cmd.Flags().StringArrayVar(&sortDesc, "sort-desc", nil, "Sort results by an attribute in descending order. Repeat for multiple sort fields.")
	cmd.Flags().IntVar(&limit, "limit", 0, "Maximum number of results to return.")
	cmd.Flags().IntVar(&offset, "offset", 0, "Number of results to skip.")
	cmd.Flags().StringVar(&cursorAfter, "cursor-after", "", "Return results after this cursor ID.")
	cmd.Flags().StringVar(&cursorBefore, "cursor-before", "", "Return results before this cursor ID.")
	return cmd
}

func newAccountCreatePasskeyCommand() *cobra.Command {
	var passkeyId string
	var name string

	cmd := &cobra.Command{
		Use:   "create-passkey",
		Short: "Start registering a passkey for the currently logged in user. The session must have signed in or completed an MFA challenge within the last 10 minutes. Pass the returned `publicKey` options to `navigator.credentials.create()`, then complete the registration with Update passkey verification. The passkey stays pending until verified, and the challenge expires after 5 minutes.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			// An unset flag must be omitted, not sent as its zero value.
			options := []account.CreatePasskeyOption{}
			if cmd.Flags().Changed("passkey-id") {
				options = append(options, service.WithCreatePasskeyPasskeyId(passkeyId))
			}
			if cmd.Flags().Changed("name") {
				options = append(options, service.WithCreatePasskeyName(name))
			}

			result, err := service.CreatePasskey(options...)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&passkeyId, "passkey-id", "", "Passkey ID. Choose a custom ID or generate a random ID with `ID.unique()`. Valid chars are a-z, A-Z, 0-9, period, hyphen, and underscore. Can't start with a special char. Max length is 36 chars.")
	cmd.Flags().StringVar(&name, "name", "", "Passkey name, shown when listing passkeys. Max length: 128 chars.")
	return cmd
}

func newAccountGetPasskeyCommand() *cobra.Command {
	var passkeyId string

	cmd := &cobra.Command{
		Use:   "get-passkey",
		Short: "Get a verified passkey of the currently logged in user by its unique ID.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.GetPasskey(passkeyId)
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&passkeyId, "passkey-id", "", "Passkey ID.")
	_ = cmd.MarkFlagRequired("passkey-id")
	return cmd
}

func newAccountUpdatePasskeyCommand() *cobra.Command {
	var passkeyId string
	var name string

	cmd := &cobra.Command{
		Use:   "update-passkey",
		Short: "Rename a passkey of the currently logged in user.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdatePasskey(passkeyId, name)
			if err != nil {
				return sdk.WrapMutationError("PATCH", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&passkeyId, "passkey-id", "", "Passkey ID.")
	_ = cmd.MarkFlagRequired("passkey-id")
	cmd.Flags().StringVar(&name, "name", "", "Passkey name. Max length: 128 chars.")
	_ = cmd.MarkFlagRequired("name")
	return cmd
}

func newAccountDeletePasskeyCommand() *cobra.Command {
	var passkeyId string

	cmd := &cobra.Command{
		Use:   "delete-passkey",
		Short: "Delete a passkey from the currently logged in user. The passkey can no longer be used to sign in, although it may remain stored on the user's device. The session must have signed in or completed an MFA challenge within the last 10 minutes.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.DeletePasskey(passkeyId)
			if err != nil {
				return sdk.WrapMutationError("DELETE", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&passkeyId, "passkey-id", "", "Passkey ID.")
	_ = cmd.MarkFlagRequired("passkey-id")
	return cmd
}

func newAccountUpdatePasskeyVerificationCommand() *cobra.Command {
	var passkeyId string
	var credential string

	cmd := &cobra.Command{
		Use:   "update-passkey-verification",
		Short: "Complete a passkey registration started with Create passkey. Pass the JSON form of the credential returned by `navigator.credentials.create()`, for example `credential.toJSON()`. Each registration can be verified once; a failed attempt requires starting it again.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)
			credentialValue, err := app.JSONObject(credential)
			if err != nil {
				return err
			}

			result, err := service.UpdatePasskeyVerification(passkeyId, credentialValue)
			if err != nil {
				return sdk.WrapMutationError("PUT", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&passkeyId, "passkey-id", "", "Passkey ID.")
	_ = cmd.MarkFlagRequired("passkey-id")
	cmd.Flags().StringVar(&credential, "credential", "", "Registration credential returned by the authenticator, in the JSON form produced by `PublicKeyCredential.toJSON()`.")
	_ = cmd.MarkFlagRequired("credential")
	return cmd
}

func newAccountUpdatePasswordCommand() *cobra.Command {
	var password string
	var oldPassword string

	cmd := &cobra.Command{
		Use:   "update-password",
		Short: "Update currently logged in user password. For validation, user is required to pass in the new password, and the old password. For users created with OAuth, Team Invites and Magic URL, oldPassword is optional.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			// An unset flag must be omitted, not sent as its zero value.
			options := []account.UpdatePasswordOption{}
			if cmd.Flags().Changed("old-password") {
				options = append(options, service.WithUpdatePasswordOldPassword(oldPassword))
			}

			result, err := service.UpdatePassword(password, options...)
			if err != nil {
				return sdk.WrapMutationError("PATCH", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&password, "password", "", "New user password. Must be at least 8 chars.")
	_ = cmd.MarkFlagRequired("password")
	cmd.Flags().StringVar(&oldPassword, "old-password", "", "Current user password. Max length: 256 chars.")
	return cmd
}

func newAccountUpdatePhoneCommand() *cobra.Command {
	var phone string
	var password string

	cmd := &cobra.Command{
		Use:   "update-phone",
		Short: "Update the currently logged in user's phone number. After updating the phone number, the phone verification status will be reset. A confirmation SMS is not sent automatically, however you can use the POST /account/verification/phone (https://appwrite.io/docs/references/cloud/client-web/account#createPhoneVerification) endpoint to send a confirmation SMS.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdatePhone(phone, password)
			if err != nil {
				return sdk.WrapMutationError("PATCH", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&phone, "phone", "", "Phone number. Format this number with a leading '+' and a country code, e.g., +16175551212.")
	_ = cmd.MarkFlagRequired("phone")
	cmd.Flags().StringVar(&password, "password", "", "User password. Must be at least 8 chars.")
	_ = cmd.MarkFlagRequired("password")
	return cmd
}

func newAccountGetPrefsCommand() *cobra.Command {

	cmd := &cobra.Command{
		Use:   "get-prefs",
		Short: "Get the preferences as a key-value object for the currently logged in user.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.GetPrefs()
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	return cmd
}

func newAccountUpdatePrefsCommand() *cobra.Command {
	var prefs string

	cmd := &cobra.Command{
		Use:   "update-prefs",
		Short: "Update currently logged in user account preferences. The object you pass is stored as is, and replaces any previous value. The maximum allowed prefs size is 64kB and throws error if exceeded.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)
			prefsValue, err := app.JSONObject(prefs)
			if err != nil {
				return err
			}

			result, err := service.UpdatePrefs(prefsValue)
			if err != nil {
				return sdk.WrapMutationError("PATCH", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&prefs, "prefs", "", "Prefs key-value JSON object.")
	_ = cmd.MarkFlagRequired("prefs")
	return cmd
}

func newAccountCreateRecoveryCommand() *cobra.Command {
	var email string
	var url string

	cmd := &cobra.Command{
		Use:   "create-recovery",
		Short: "Sends the user an email with a temporary secret key for password reset. When the user clicks the confirmation link he is redirected back to your app password reset URL with the secret key and email address values attached to the URL query string. Use the query string params to submit a request to the PUT /account/recovery (https://appwrite.io/docs/references/cloud/client-web/account#updateRecovery) endpoint to complete the process. The verification link sent to the user's email address is valid for 1 hour.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.CreateRecovery(email, url)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&email, "email", "", "User email.")
	_ = cmd.MarkFlagRequired("email")
	cmd.Flags().StringVar(&url, "url", "", "URL to redirect the user back to your app from the recovery email. Only URLs from hostnames in your project platform list are allowed. This requirement helps to prevent an open redirect (https://cheatsheetseries.owasp.org/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.html) attack against your project API.")
	_ = cmd.MarkFlagRequired("url")
	return cmd
}

func newAccountUpdateRecoveryCommand() *cobra.Command {
	var userId string
	var secret string
	var password string

	cmd := &cobra.Command{
		Use:   "update-recovery",
		Short: "Use this endpoint to complete the user account password reset. Both the userId and secret arguments will be passed as query parameters to the redirect URL you have provided when sending your request to the POST /account/recovery (https://appwrite.io/docs/references/cloud/client-web/account#createRecovery) endpoint.\n\nPlease note that in order to avoid a Redirect Attack (https://github.com/OWASP/CheatSheetSeries/blob/master/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.md) the only valid redirect URLs are the ones from domains you have set when adding your platforms in the console interface.\n\nThe new password must satisfy the project's enabled password policies, including custom deny lists. Dictionary entries match the entire password case-sensitively; personal-data terms match substrings case-insensitively. Personal-data validation runs after token verification against the recovered user's ID, name, email, and phone, closing the previous recovery gap for profile-based checks. A rejected password leaves the existing credentials unchanged and the recovery token usable.\n",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdateRecovery(userId, secret, password)
			if err != nil {
				return sdk.WrapMutationError("PUT", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&userId, "user-id", "", "User ID.")
	_ = cmd.MarkFlagRequired("user-id")
	cmd.Flags().StringVar(&secret, "secret", "", "Valid reset token.")
	_ = cmd.MarkFlagRequired("secret")
	cmd.Flags().StringVar(&password, "password", "", "New user password. Must be between 8 and 256 chars.")
	_ = cmd.MarkFlagRequired("password")
	return cmd
}

func newAccountCreateRecoveryOTPCommand() *cobra.Command {
	var email string
	var phrase bool

	cmd := &cobra.Command{
		Use:   "create-recovery-otp",
		Short: "Use this endpoint to send a 6-digit password recovery code to the user's email address. Unlike createRecovery (https://appwrite.io/docs/references/cloud/client-web/account#createRecovery), this method requires no redirect URL, which makes it suitable for mobile and desktop apps that cannot host a recovery page. Learn more about how to complete the recovery process (https://appwrite.io/docs/references/cloud/client-web/account#updateRecoveryOTP). The code sent to the user's email address is valid for 15 minutes.\n\nEnable the phrase parameter to include a randomly generated security phrase in both the email and the response. Showing that phrase in your app lets the user confirm the email genuinely came from your request, which helps protect against phishing.\n",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			// An unset flag must be omitted, not sent as its zero value.
			options := []account.CreateRecoveryOTPOption{}
			if cmd.Flags().Changed("phrase") {
				options = append(options, service.WithCreateRecoveryOTPPhrase(phrase))
			}

			result, err := service.CreateRecoveryOTP(email, options...)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&email, "email", "", "User email.")
	_ = cmd.MarkFlagRequired("email")
	cmd.Flags().BoolVar(&phrase, "phrase", false, "Toggle for security phrase. If enabled, email will be sent with a randomly generated phrase and the phrase will also be included in the response. Confirming phrases match increases the security of your authentication flow.")
	cmd.Flags().Lookup("phrase").NoOptDefVal = "true"
	return cmd
}

func newAccountUpdateRecoveryOTPCommand() *cobra.Command {
	var tokenId string
	var secret string
	var password string

	cmd := &cobra.Command{
		Use:   "update-recovery-otp",
		Short: "Use this endpoint to complete the user password recovery process using the 6-digit code that was emailed by createRecoveryOTP (https://appwrite.io/docs/references/cloud/client-web/account#createRecoveryOTP). Pass the token's `$id` that createRecoveryOTP returned as tokenId, along with the secret code from the email and the new password to set. If confirmed, this route will return a 200 status code, the code is consumed and the user's password is updated.\n\nThe new password must satisfy the project's enabled password policies, including custom deny lists. Dictionary entries match the entire password case-sensitively; personal-data terms match substrings case-insensitively. Personal-data validation runs after token verification against the recovered user's ID, name, email, and phone, closing the previous recovery gap for profile-based checks. A rejected password leaves the existing credentials unchanged and the recovery token usable.\n",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdateRecoveryOTP(tokenId, secret, password)
			if err != nil {
				return sdk.WrapMutationError("PUT", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&tokenId, "token-id", "", "Token ID: the `$id` of the token createRecoveryOTP returned.")
	_ = cmd.MarkFlagRequired("token-id")
	cmd.Flags().StringVar(&secret, "secret", "", "Valid recovery OTP code.")
	_ = cmd.MarkFlagRequired("secret")
	cmd.Flags().StringVar(&password, "password", "", "New user password. Must be between 8 and 256 chars.")
	_ = cmd.MarkFlagRequired("password")
	return cmd
}

func newAccountListSessionsCommand() *cobra.Command {
	var total bool

	cmd := &cobra.Command{
		Use:   "list-sessions",
		Short: "Get the list of active sessions across different devices for the currently logged in user.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			// An unset flag must be omitted, not sent as its zero value.
			options := []account.ListSessionsOption{}
			if cmd.Flags().Changed("total") {
				options = append(options, service.WithListSessionsTotal(total))
			}

			result, err := service.ListSessions(options...)
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().BoolVar(&total, "total", false, "When set to false, the total count returned will be 0 and will not be calculated.")
	cmd.Flags().Lookup("total").NoOptDefVal = "true"
	return cmd
}

func newAccountDeleteSessionsCommand() *cobra.Command {
	var current bool

	cmd := &cobra.Command{
		Use:   "delete-sessions",
		Short: "Delete all sessions from the user account and remove any sessions cookies from the end client. Pass `current` as false to keep the session making the request and sign out of every other session.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			// An unset flag must be omitted, not sent as its zero value.
			options := []account.DeleteSessionsOption{}
			if cmd.Flags().Changed("current") {
				options = append(options, service.WithDeleteSessionsCurrent(current))
			}

			result, err := service.DeleteSessions(options...)
			if err != nil {
				return sdk.WrapMutationError("DELETE", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().BoolVar(&current, "current", false, "Delete the current session too. Use false to sign out of every other session while staying signed in on this one.")
	cmd.Flags().Lookup("current").NoOptDefVal = "true"
	return cmd
}

func newAccountCreateAnonymousSessionCommand() *cobra.Command {

	cmd := &cobra.Command{
		Use:   "create-anonymous-session",
		Short: "Use this endpoint to allow a new user to register an anonymous account in your project. This route will also create a new session for the user. To allow the new user to convert an anonymous account to a normal account, you need to update its email and password (https://appwrite.io/docs/references/cloud/client-web/account#updateEmail) or create an OAuth2 session (https://appwrite.io/docs/references/cloud/client-web/account#CreateOAuth2Session).",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.CreateAnonymousSession()
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	return cmd
}

func newAccountCreateEmailPasswordSessionCommand() *cobra.Command {
	var email string
	var password string
	var duration int

	cmd := &cobra.Command{
		Use:   "create-email-password-session",
		Short: "Allow the user to login into their account by providing a valid email and password combination. This route will create a new session for the user. Use the optional `duration` parameter to create a shorter session, for example when the user doesn't choose \"remember me\". It must be at least 60 seconds and cannot exceed the project maximum session length.\n\nA user is limited to 10 active sessions at a time by default. Learn more about session limits (https://appwrite.io/docs/authentication-security#limits).",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			// An unset flag must be omitted, not sent as its zero value.
			options := []account.CreateEmailPasswordSessionOption{}
			if cmd.Flags().Changed("duration") {
				options = append(options, service.WithCreateEmailPasswordSessionDuration(duration))
			}

			result, err := service.CreateEmailPasswordSession(email, password, options...)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&email, "email", "", "User email.")
	_ = cmd.MarkFlagRequired("email")
	cmd.Flags().StringVar(&password, "password", "", "User password. Must be at least 8 chars.")
	_ = cmd.MarkFlagRequired("password")
	cmd.Flags().IntVar(&duration, "duration", 0, "Session length in seconds. Minimum is 60 seconds, and it cannot exceed the project maximum session length. Defaults to the project maximum session length.")
	return cmd
}

func newAccountCreateIdTokenSessionCommand() *cobra.Command {
	var provider string
	var idToken string
	var nonce string
	var accessToken string
	var accessTokenExpiry int
	var name string

	cmd := &cobra.Command{
		Use:   "create-id-token-session",
		Short: "Allow the user to login to their account using an OpenID Connect ID token obtained natively from the OAuth2 provider, for example via Google Credential Manager on Android or Sign in with Apple on iOS. No browser or redirect is involved: the ID token is verified against the provider's published signing keys and a session is created in a single request.\n\nNative sign-in is switched on per provider with its nativeEnabled setting. It is independent of the browser-based flow's enabled setting, which has no effect on this endpoint. The token's audience must match the provider's configured client ID or one of its native client IDs; tokens issued for any other client ID are rejected. For Sign in with Apple, register your app's bundle ID as a native client ID. For Google, the web client ID used by Credential Manager is usually the configured client ID; add your Android and iOS client IDs as native client IDs if your app requests tokens for them.\n\nPass the raw nonce used when requesting the ID token so it can be validated against the token's nonce claim. When signing in with Apple, the nonce is required: hash it with SHA-256 before passing it to the Apple SDK, and send the raw value here - Apple tokens requested without a nonce are rejected. For Google the nonce is optional: it is validated whenever the token carries one, and ignored when the provider issued the token without one. Apple only returns the user's name on the first authorization, and never inside the ID token - capture it on the client and pass it via the name parameter.\n\nIf there is already an active session, the new session will be attached to the logged-in account. If there are no active sessions, the server will attempt to look for a user with the same email address as the verified email received from the provider and attach the new session to the existing user. If no matching user is found - the server will create a new user.\n\nThis flow does not return provider refresh tokens. You may pass an access token the provider handed your client, along with its lifetime, to store it on the session - but Appwrite cannot renew it once it expires. If your app needs long-lived access to provider APIs, use the browser-based OAuth2 flow instead.\n\nA user is limited to 10 active sessions at a time by default. Learn more about session limits (https://appwrite.io/docs/authentication-security#limits).\n",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			// An unset flag must be omitted, not sent as its zero value.
			options := []account.CreateIdTokenSessionOption{}
			if cmd.Flags().Changed("nonce") {
				options = append(options, service.WithCreateIdTokenSessionNonce(nonce))
			}
			if cmd.Flags().Changed("access-token") {
				options = append(options, service.WithCreateIdTokenSessionAccessToken(accessToken))
			}
			if cmd.Flags().Changed("access-token-expiry") {
				options = append(options, service.WithCreateIdTokenSessionAccessTokenExpiry(accessTokenExpiry))
			}
			if cmd.Flags().Changed("name") {
				options = append(options, service.WithCreateIdTokenSessionName(name))
			}

			result, err := service.CreateIdTokenSession(provider, idToken, options...)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&provider, "provider", "", "OAuth2 provider that issued the ID token. Currently, supported providers are: apple, google.")
	_ = cmd.MarkFlagRequired("provider")
	cmd.Flags().StringVar(&idToken, "id-token", "", "OpenID Connect ID token (JWT) obtained natively from the provider, for example via Google Credential Manager or Sign in with Apple.")
	_ = cmd.MarkFlagRequired("id-token")
	cmd.Flags().StringVar(&nonce, "nonce", "", "Raw nonce used when requesting the ID token. Required for Apple, and whenever the token carries a nonce claim, which must match it. Ignored when the provider issued the token without a nonce.")
	cmd.Flags().StringVar(&accessToken, "access-token", "", "Provider access token to store alongside the session for calling provider APIs. Never used for authentication.")
	cmd.Flags().IntVar(&accessTokenExpiry, "access-token-expiry", 0, "Seconds until the provider access token expires, as reported by the provider. Stored so clients can tell when the stored token goes stale.")
	cmd.Flags().StringVar(&name, "name", "", "User name. Only used when creating a new user and the ID token has no name claim, such as on the first Sign in with Apple authorization.")
	return cmd
}

func newAccountCreateLDAPSessionCommand() *cobra.Command {
	var username string
	var password string
	var duration int

	cmd := &cobra.Command{
		Use:   "create-ldap-session",
		Short: "Allow the user to login into their account by providing the username and password they use in the project's LDAP directory. The directory verifies the password; on the first sign-in an account is created from the directory entry, and on later sign-ins the name, email and phone follow the directory. This endpoint requires LDAP to be configured and enabled for the project. A user is limited to 10 active sessions at a time by default. Learn more about session limits (https://appwrite.io/docs/authentication-security#limits).",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			// An unset flag must be omitted, not sent as its zero value.
			options := []account.CreateLDAPSessionOption{}
			if cmd.Flags().Changed("duration") {
				options = append(options, service.WithCreateLDAPSessionDuration(duration))
			}

			result, err := service.CreateLDAPSession(username, password, options...)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&username, "username", "", "Directory username, matched against the username attribute of the project's LDAP configuration.")
	_ = cmd.MarkFlagRequired("username")
	cmd.Flags().StringVar(&password, "password", "", "Directory password.")
	_ = cmd.MarkFlagRequired("password")
	cmd.Flags().IntVar(&duration, "duration", 0, "Session length in seconds. Minimum is 60 seconds, and it cannot exceed the project maximum session length. Defaults to the project maximum session length.")
	return cmd
}

func newAccountUpdateMagicURLSessionCommand() *cobra.Command {
	var userId string
	var secret string

	cmd := &cobra.Command{
		Use:   "update-magic-url-session",
		Short: "Use this endpoint to create a session from token. Provide the tokenId and secret parameters from authentication flows initiated by token creation: the token's `$id` from email and phone token creation, or the `tokenId` and `secret` query parameters a magic URL or OAuth2 token redirect adds. A secret only works with its own token. tokenId replaces the earlier userId parameter, which the API still accepts in its place.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdateMagicURLSession(userId, secret)
			if err != nil {
				return sdk.WrapMutationError("PUT", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&userId, "user-id", "", "User ID. Choose a custom ID or generate a random ID with `ID.unique()`. Valid chars are a-z, A-Z, 0-9, period, hyphen, and underscore. Can't start with a special char. Max length is 36 chars.")
	_ = cmd.MarkFlagRequired("user-id")
	cmd.Flags().StringVar(&secret, "secret", "", "Valid verification token.")
	_ = cmd.MarkFlagRequired("secret")
	return cmd
}

func newAccountUpdatePhoneSessionCommand() *cobra.Command {
	var userId string
	var secret string

	cmd := &cobra.Command{
		Use:   "update-phone-session",
		Short: "Use this endpoint to create a session from token. Provide the tokenId and secret parameters from authentication flows initiated by token creation: the token's `$id` from email and phone token creation, or the `tokenId` and `secret` query parameters a magic URL or OAuth2 token redirect adds. A secret only works with its own token. tokenId replaces the earlier userId parameter, which the API still accepts in its place.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdatePhoneSession(userId, secret)
			if err != nil {
				return sdk.WrapMutationError("PUT", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&userId, "user-id", "", "User ID. Choose a custom ID or generate a random ID with `ID.unique()`. Valid chars are a-z, A-Z, 0-9, period, hyphen, and underscore. Can't start with a special char. Max length is 36 chars.")
	_ = cmd.MarkFlagRequired("user-id")
	cmd.Flags().StringVar(&secret, "secret", "", "Valid verification token.")
	_ = cmd.MarkFlagRequired("secret")
	return cmd
}

func newAccountCreateSessionCommand() *cobra.Command {
	var tokenId string
	var secret string

	cmd := &cobra.Command{
		Use:   "create-session",
		Short: "Use this endpoint to create a session from token. Provide the tokenId and secret parameters from authentication flows initiated by token creation: the token's `$id` from email and phone token creation, or the `tokenId` and `secret` query parameters a magic URL or OAuth2 token redirect adds. A secret only works with its own token. tokenId replaces the earlier userId parameter, which the API still accepts in its place.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.CreateSession(tokenId, secret)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&tokenId, "token-id", "", "Token ID: the `$id` of the token a token creation method returned, or the `tokenId` query parameter of a magic URL or OAuth2 token redirect.")
	_ = cmd.MarkFlagRequired("token-id")
	cmd.Flags().StringVar(&secret, "secret", "", "Secret of a token generated by login methods. For example, the `createMagicURLToken` or `createPhoneToken` methods.")
	_ = cmd.MarkFlagRequired("secret")
	return cmd
}

func newAccountGetSessionCommand() *cobra.Command {
	var sessionId string

	cmd := &cobra.Command{
		Use:   "get-session",
		Short: "Use this endpoint to get a logged in user's session using a Session ID. Inputting 'current' will return the current session being used.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.GetSession(sessionId)
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&sessionId, "session-id", "", "Session ID. Use the string 'current' to get the current device session.")
	_ = cmd.MarkFlagRequired("session-id")
	return cmd
}

func newAccountUpdateSessionCommand() *cobra.Command {
	var sessionId string

	cmd := &cobra.Command{
		Use:   "update-session",
		Short: "Use this endpoint to extend a session's length. Extending a session is useful when session expiry is short. If the session was created using an OAuth provider, this endpoint refreshes the access token from the provider.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdateSession(sessionId)
			if err != nil {
				return sdk.WrapMutationError("PATCH", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&sessionId, "session-id", "", "Session ID. Use the string 'current' to update the current device session.")
	_ = cmd.MarkFlagRequired("session-id")
	return cmd
}

func newAccountDeleteSessionCommand() *cobra.Command {
	var sessionId string

	cmd := &cobra.Command{
		Use:   "delete-session",
		Short: "Logout the user. Use 'current' as the session ID to logout on this device, use a session ID to logout on another device. If you're looking to logout the user on all devices, use Delete Sessions (https://appwrite.io/docs/references/cloud/client-web/account#deleteSessions) instead.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.DeleteSession(sessionId)
			if err != nil {
				return sdk.WrapMutationError("DELETE", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&sessionId, "session-id", "", "Session ID. Use the string 'current' to delete the current device session.")
	_ = cmd.MarkFlagRequired("session-id")
	return cmd
}

func newAccountUpdateStatusCommand() *cobra.Command {

	cmd := &cobra.Command{
		Use:   "update-status",
		Short: "Block the currently logged in user account. Behind the scene, the user record is not deleted but permanently blocked from any access. To completely delete a user, use the Users API instead.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdateStatus()
			if err != nil {
				return sdk.WrapMutationError("PATCH", err)
			}

			return app.Render(result)
		},
	}

	return cmd
}

func newAccountCreateEmailTokenCommand() *cobra.Command {
	var userId string
	var email string
	var phrase bool

	cmd := &cobra.Command{
		Use:   "create-email-token",
		Short: "Sends the user an email with a secret key for creating a session. If the email address has never been used, a new account is created using the provided `userId`, or a random ID when it is omitted. Otherwise, the existing account keeps its own ID, and the response doesn't reveal whether the address has an account. Then, the user will receive an email with the one-time password. Pass the returned token's `$id` as tokenId, with the secret, in a request to the POST /v1/account/sessions/token (https://appwrite.io/docs/references/cloud/client-web/account#createSession) endpoint to complete the login process. The secret sent to the user's email is valid for 15 minutes.\n\nA user is limited to 10 active sessions at a time by default. Learn more about session limits (https://appwrite.io/docs/authentication-security#limits).\n",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			// An unset flag must be omitted, not sent as its zero value.
			options := []account.CreateEmailTokenOption{}
			if cmd.Flags().Changed("phrase") {
				options = append(options, service.WithCreateEmailTokenPhrase(phrase))
			}

			result, err := service.CreateEmailToken(userId, email, options...)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&userId, "user-id", "", "ID for a new account. Optional: if the email address has never been used, a new account is created with this ID, or a random one when omitted. Valid chars are a-z, A-Z, 0-9, period, hyphen, and underscore. Can't start with a special char. Max length is 36 chars. If the address already has an account, it keeps its own ID. Either way, pass the returned token's `$id` as tokenId to createSession.")
	_ = cmd.MarkFlagRequired("user-id")
	cmd.Flags().StringVar(&email, "email", "", "User email.")
	_ = cmd.MarkFlagRequired("email")
	cmd.Flags().BoolVar(&phrase, "phrase", false, "Toggle for security phrase. If enabled, email will be send with a randomly generated phrase and the phrase will also be included in the response. Confirming phrases match increases the security of your authentication flow.")
	cmd.Flags().Lookup("phrase").NoOptDefVal = "true"
	return cmd
}

func newAccountCreateMagicURLTokenCommand() *cobra.Command {
	var userId string
	var email string
	var url string
	var phrase bool

	cmd := &cobra.Command{
		Use:   "create-magic-url-token",
		Short: "Sends the user an email with a secret key for creating a session. If the email address has never been used, a new user is created with the provided `userId`, or a random ID when it is omitted. Otherwise, the existing account keeps its own ID, and the response doesn't reveal whether the address has an account. When the user clicks the link in the email, the user is redirected back to the URL you provided with the `tokenId` and `secret` values attached to the URL query string. Pass them as tokenId and secret to submit a request to the POST /v1/account/sessions/token (https://appwrite.io/docs/references/cloud/client-web/account#createSession) endpoint to complete the login process. The link sent to the user's email address is valid for 1 hour.\n\nA user is limited to 10 active sessions at a time by default. Learn more about session limits (https://appwrite.io/docs/authentication-security#limits).\n",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			// An unset flag must be omitted, not sent as its zero value.
			options := []account.CreateMagicURLTokenOption{}
			if cmd.Flags().Changed("url") {
				options = append(options, service.WithCreateMagicURLTokenUrl(url))
			}
			if cmd.Flags().Changed("phrase") {
				options = append(options, service.WithCreateMagicURLTokenPhrase(phrase))
			}

			result, err := service.CreateMagicURLToken(userId, email, options...)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&userId, "user-id", "", "ID for a new account. Optional: if the email address has never been used, a new account is created with this ID, or a random one when omitted. Valid chars are a-z, A-Z, 0-9, period, hyphen, and underscore. Can't start with a special char. Max length is 36 chars. If the address already has an account, it keeps its own ID. The link sent to the user carries tokenId and secret for createSession.")
	_ = cmd.MarkFlagRequired("user-id")
	cmd.Flags().StringVar(&email, "email", "", "User email.")
	_ = cmd.MarkFlagRequired("email")
	cmd.Flags().StringVar(&url, "url", "", "URL to redirect the user back to your app from the magic URL login. Only URLs from hostnames in your project platform list are allowed. This requirement helps to prevent an open redirect (https://cheatsheetseries.owasp.org/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.html) attack against your project API.")
	cmd.Flags().BoolVar(&phrase, "phrase", false, "Toggle for security phrase. If enabled, email will be send with a randomly generated phrase and the phrase will also be included in the response. Confirming phrases match increases the security of your authentication flow.")
	cmd.Flags().Lookup("phrase").NoOptDefVal = "true"
	return cmd
}

func newAccountCreateOAuth2TokenCommand() *cobra.Command {
	var provider string
	var success string
	var failure string
	var scopes []string
	var state string

	cmd := &cobra.Command{
		Use:   "create-o-auth-2-token",
		Short: "Allow the user to login to their account using the OAuth2 provider of their choice. Each OAuth2 provider should be enabled from the Appwrite console first. Use the success and failure arguments to provide a redirect URL's back to your app when login is completed. \n\nIf authentication succeeds, `userId` and `secret` of a token will be appended to the success URL as query parameters. These can be used to create a new session using the Create session (https://appwrite.io/docs/references/cloud/client-web/account#createSession) endpoint.\n\nIf there is already an active session, the OAuth2 identity is attached to the logged-in account and that session stays active until the token is exchanged for a new one.\n\nA user is limited to 10 active sessions at a time by default. Learn more about session limits (https://appwrite.io/docs/authentication-security#limits).",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			// An unset flag must be omitted, not sent as its zero value.
			options := []account.CreateOAuth2TokenOption{}
			if cmd.Flags().Changed("success") {
				options = append(options, service.WithCreateOAuth2TokenSuccess(success))
			}
			if cmd.Flags().Changed("failure") {
				options = append(options, service.WithCreateOAuth2TokenFailure(failure))
			}
			if cmd.Flags().Changed("scopes") {
				options = append(options, service.WithCreateOAuth2TokenScopes(app.StringSlice(scopes)))
			}
			if cmd.Flags().Changed("state") {
				options = append(options, service.WithCreateOAuth2TokenState(state))
			}

			result, err := service.CreateOAuth2Token(provider, options...)
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&provider, "provider", "", "OAuth2 Provider. Currently, supported providers are: amazon, apple, appwrite, atlassian, auth0, authentik, autodesk, bird, bitbucket, bitly, box, clerk, cloudflare, dailymotion, discord, disqus, dropbox, etsy, facebook, figma, fusionauth, github, gitlab, google, huggingface, instagram, kakao, keycloak, kick, line, linear, linkedin, microsoft, naver, netlify, notion, oidc, okta, patreon, paypal, paypalSandbox, podio, railway, reddit, resend, roblox, salesforce, slack, spotify, strava, stripe, supabase, tiktok, tradeshift, tradeshiftBox, twitch, vercel, vipps, vippsSandbox, vk, webflow, wordpress, workos, x, yahoo, yammer, yandex, zoho, zoom.")
	_ = cmd.MarkFlagRequired("provider")
	cmd.Flags().StringVar(&success, "success", "", "URL to redirect back to your app after a successful login attempt.  Only URLs from hostnames in your project's platform list are allowed. This requirement helps to prevent an open redirect (https://cheatsheetseries.owasp.org/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.html) attack against your project API.")
	cmd.Flags().StringVar(&failure, "failure", "", "URL to redirect back to your app after a failed login attempt.  Only URLs from hostnames in your project's platform list are allowed. This requirement helps to prevent an open redirect (https://cheatsheetseries.owasp.org/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.html) attack against your project API.")
	cmd.Flags().StringArrayVar(&scopes, "scopes", nil, "A list of custom OAuth2 scopes. Check each provider internal docs for a list of supported scopes. Maximum of 100 scopes are allowed, each 4096 characters long. Repeat the flag for each value.")
	cmd.Flags().StringVar(&state, "state", "", "An opaque value your app generates and keeps, for example in a cookie. It is returned unchanged as the `state` query parameter on the success and failure URLs, so your app can check that the sign-in it receives is one it started. Printable ASCII only (RFC 6749 Appendix A.5). Max length: 256 chars.")
	return cmd
}

func newAccountCreatePasskeyTokenCommand() *cobra.Command {

	cmd := &cobra.Command{
		Use:   "create-passkey-token",
		Short: "Start signing in with a passkey. No email or user ID is needed: pass the returned `publicKey` options to `navigator.credentials.get()` and the user picks one of their passkeys. Then call Update passkey token with the credential to receive a token, and exchange it with Create session. The challenge expires after 5 minutes.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.CreatePasskeyToken()
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	return cmd
}

func newAccountUpdatePasskeyTokenCommand() *cobra.Command {
	var challengeId string
	var credential string

	cmd := &cobra.Command{
		Use:   "update-passkey-token",
		Short: "Complete a passkey sign-in started with Create passkey token. Pass the challenge ID and the JSON form of the credential returned by `navigator.credentials.get()`, for example `credential.toJSON()`. The returned token includes its secret and expires after 1 minute: exchange it for a session with Create session. Passkeys require user verification, so the session also satisfies MFA. Each challenge can only be used once.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)
			credentialValue, err := app.JSONObject(credential)
			if err != nil {
				return err
			}

			result, err := service.UpdatePasskeyToken(challengeId, credentialValue)
			if err != nil {
				return sdk.WrapMutationError("PUT", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&challengeId, "challenge-id", "", "Challenge ID returned by createPasskeyToken.")
	_ = cmd.MarkFlagRequired("challenge-id")
	cmd.Flags().StringVar(&credential, "credential", "", "Authentication credential returned by the authenticator, in the JSON form produced by `PublicKeyCredential.toJSON()`.")
	_ = cmd.MarkFlagRequired("credential")
	return cmd
}

func newAccountCreatePhoneTokenCommand() *cobra.Command {
	var userId string
	var phone string

	cmd := &cobra.Command{
		Use:   "create-phone-token",
		Short: "Sends the user an SMS with a secret key for creating a session. If the phone number has never been used, a new user is created with the provided `userId`, or a random ID when it is omitted. Otherwise, the existing account keeps its own ID, and the response doesn't reveal whether the number has an account. Pass the returned token's `$id` as tokenId, with the secret, in a request to the POST /v1/account/sessions/token (https://appwrite.io/docs/references/cloud/client-web/account#createSession) endpoint to complete the login process. The secret sent to the user's phone is valid for 15 minutes.\n\nA user is limited to 10 active sessions at a time by default. Learn more about session limits (https://appwrite.io/docs/authentication-security#limits).",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.CreatePhoneToken(userId, phone)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&userId, "user-id", "", "ID for a new account. Optional: if the phone number has never been used, a new account is created with this ID, or a random one when omitted. Valid chars are a-z, A-Z, 0-9, period, hyphen, and underscore. Can't start with a special char. Max length is 36 chars. If the number already has an account, it keeps its own ID. Either way, pass the returned token's `$id` as tokenId to createSession.")
	_ = cmd.MarkFlagRequired("user-id")
	cmd.Flags().StringVar(&phone, "phone", "", "Phone number. Format this number with a leading '+' and a country code, e.g., +16175551212.")
	_ = cmd.MarkFlagRequired("phone")
	return cmd
}

func newAccountCreateEmailVerificationCommand() *cobra.Command {
	var url string

	cmd := &cobra.Command{
		Use:   "create-email-verification",
		Short: "Use this endpoint to send a verification message to your user email address to confirm they are the valid owners of that address. Both the userId and secret arguments will be passed as query parameters to the URL you have provided to be attached to the verification email. The provided URL should redirect the user back to your app and allow you to complete the verification process by verifying both the userId and secret parameters. Learn more about how to complete the verification process (https://appwrite.io/docs/references/cloud/client-web/account#updateVerification). The verification link sent to the user's email address is valid for 7 days.\n\nPlease note that in order to avoid a Redirect Attack (https://github.com/OWASP/CheatSheetSeries/blob/master/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.md), the only valid redirect URLs are the ones from domains you have set when adding your platforms in the console interface.\n",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.CreateEmailVerification(url)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&url, "url", "", "URL to redirect the user back to your app from the verification email. Only URLs from hostnames in your project platform list are allowed. This requirement helps to prevent an open redirect (https://cheatsheetseries.owasp.org/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.html) attack against your project API.")
	_ = cmd.MarkFlagRequired("url")
	return cmd
}

func newAccountCreateVerificationCommand() *cobra.Command {
	var url string

	cmd := &cobra.Command{
		Use:   "create-verification",
		Short: "Use this endpoint to send a verification message to your user email address to confirm they are the valid owners of that address. Both the userId and secret arguments will be passed as query parameters to the URL you have provided to be attached to the verification email. The provided URL should redirect the user back to your app and allow you to complete the verification process by verifying both the userId and secret parameters. Learn more about how to complete the verification process (https://appwrite.io/docs/references/cloud/client-web/account#updateVerification). The verification link sent to the user's email address is valid for 7 days.\n\nPlease note that in order to avoid a Redirect Attack (https://github.com/OWASP/CheatSheetSeries/blob/master/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.md), the only valid redirect URLs are the ones from domains you have set when adding your platforms in the console interface.\n",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.CreateVerification(url)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&url, "url", "", "URL to redirect the user back to your app from the verification email. Only URLs from hostnames in your project platform list are allowed. This requirement helps to prevent an open redirect (https://cheatsheetseries.owasp.org/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.html) attack against your project API.")
	_ = cmd.MarkFlagRequired("url")
	return cmd
}

func newAccountUpdateEmailVerificationCommand() *cobra.Command {
	var userId string
	var secret string

	cmd := &cobra.Command{
		Use:   "update-email-verification",
		Short: "Use this endpoint to complete the user email verification process. Use both the userId and secret parameters that were attached to your app URL to verify the user email ownership. If confirmed this route will return a 200 status code.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdateEmailVerification(userId, secret)
			if err != nil {
				return sdk.WrapMutationError("PUT", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&userId, "user-id", "", "User ID.")
	_ = cmd.MarkFlagRequired("user-id")
	cmd.Flags().StringVar(&secret, "secret", "", "Valid verification token.")
	_ = cmd.MarkFlagRequired("secret")
	return cmd
}

func newAccountUpdateVerificationCommand() *cobra.Command {
	var userId string
	var secret string

	cmd := &cobra.Command{
		Use:   "update-verification",
		Short: "Use this endpoint to complete the user email verification process. Use both the userId and secret parameters that were attached to your app URL to verify the user email ownership. If confirmed this route will return a 200 status code.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdateVerification(userId, secret)
			if err != nil {
				return sdk.WrapMutationError("PUT", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&userId, "user-id", "", "User ID.")
	_ = cmd.MarkFlagRequired("user-id")
	cmd.Flags().StringVar(&secret, "secret", "", "Valid verification token.")
	_ = cmd.MarkFlagRequired("secret")
	return cmd
}

func newAccountCreateEmailVerificationOTPCommand() *cobra.Command {
	var phrase bool

	cmd := &cobra.Command{
		Use:   "create-email-verification-otp",
		Short: "Use this endpoint to send a 6-digit verification code to the currently logged in user's email address. Unlike createEmailVerification (https://appwrite.io/docs/references/cloud/client-web/account#createEmailVerification), this method requires no redirect URL, which makes it suitable for mobile and desktop apps that cannot host a verification page. Learn more about how to complete the verification process (https://appwrite.io/docs/references/cloud/client-web/account#updateEmailVerificationOTP). The code sent to the user's email address is valid for 15 minutes.\n\nEnable the phrase parameter to include a randomly generated security phrase in both the email and the response. Showing that phrase in your app lets the user confirm the email genuinely came from your request, which helps protect against phishing.\n",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			// An unset flag must be omitted, not sent as its zero value.
			options := []account.CreateEmailVerificationOTPOption{}
			if cmd.Flags().Changed("phrase") {
				options = append(options, service.WithCreateEmailVerificationOTPPhrase(phrase))
			}

			result, err := service.CreateEmailVerificationOTP(options...)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().BoolVar(&phrase, "phrase", false, "Toggle for security phrase. If enabled, email will be sent with a randomly generated phrase and the phrase will also be included in the response. Confirming phrases match increases the security of your authentication flow.")
	cmd.Flags().Lookup("phrase").NoOptDefVal = "true"
	return cmd
}

func newAccountUpdateEmailVerificationOTPCommand() *cobra.Command {
	var userId string
	var secret string

	cmd := &cobra.Command{
		Use:   "update-email-verification-otp",
		Short: "Use this endpoint to complete the user email verification process using the 6-digit code that was emailed by createEmailVerificationOTP (https://appwrite.io/docs/references/cloud/client-web/account#createEmailVerificationOTP). Pass the userId of the user being verified along with the secret code from the email. If confirmed, this route will return a 200 status code and the code is consumed.\n",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdateEmailVerificationOTP(userId, secret)
			if err != nil {
				return sdk.WrapMutationError("PUT", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&userId, "user-id", "", "User ID.")
	_ = cmd.MarkFlagRequired("user-id")
	cmd.Flags().StringVar(&secret, "secret", "", "Valid verification OTP code.")
	_ = cmd.MarkFlagRequired("secret")
	return cmd
}

func newAccountCreatePhoneVerificationCommand() *cobra.Command {

	cmd := &cobra.Command{
		Use:   "create-phone-verification",
		Short: "Use this endpoint to send a verification SMS to the currently logged in user. This endpoint is meant for use after updating a user's phone number using the accountUpdatePhone (https://appwrite.io/docs/references/cloud/client-web/account#updatePhone) endpoint. Learn more about how to complete the verification process (https://appwrite.io/docs/references/cloud/client-web/account#updatePhoneVerification). The verification code sent to the user's phone number is valid for 15 minutes.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.CreatePhoneVerification()
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	return cmd
}

func newAccountUpdatePhoneVerificationCommand() *cobra.Command {
	var userId string
	var secret string

	cmd := &cobra.Command{
		Use:   "update-phone-verification",
		Short: "Use this endpoint to complete the user phone verification process. Use the userId and secret that were sent to your user's phone number to verify the user email ownership. If confirmed this route will return a 200 status code.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForConsole()
			if err != nil {
				return err
			}
			service := account.New(client)

			result, err := service.UpdatePhoneVerification(userId, secret)
			if err != nil {
				return sdk.WrapMutationError("PUT", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&userId, "user-id", "", "User ID.")
	_ = cmd.MarkFlagRequired("user-id")
	cmd.Flags().StringVar(&secret, "secret", "", "Valid verification token.")
	_ = cmd.MarkFlagRequired("secret")
	return cmd
}
