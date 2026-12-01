package services

import (
	"github.com/spf13/cobra"

	"github.com/appwrite/sdk-for-go/v7/analytics"

	"github.com/appwrite/sdk-for-cli/internal/app"
	"github.com/appwrite/sdk-for-cli/internal/query"
	"github.com/appwrite/sdk-for-cli/internal/sdk"
)

// NewAnalyticsCommand builds the `analytics` command tree.
func NewAnalyticsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "analytics",
		Short: "",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(newAnalyticsListPropertiesCommand())
	cmd.AddCommand(newAnalyticsCreatePropertyCommand())
	cmd.AddCommand(newAnalyticsGetPropertyCommand())
	cmd.AddCommand(newAnalyticsUpdatePropertyCommand())
	cmd.AddCommand(newAnalyticsDeletePropertyCommand())
	cmd.AddCommand(newAnalyticsListAnnotationsCommand())
	cmd.AddCommand(newAnalyticsCreateAnnotationCommand())
	cmd.AddCommand(newAnalyticsGetAnnotationCommand())
	cmd.AddCommand(newAnalyticsUpdateAnnotationCommand())
	cmd.AddCommand(newAnalyticsDeleteAnnotationCommand())
	cmd.AddCommand(newAnalyticsCreateEventCommand())
	cmd.AddCommand(newAnalyticsListMetricsCommand())

	return cmd
}

func newAnalyticsListPropertiesCommand() *cobra.Command {
	var queries []string
	var search string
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
		Use:   "list-properties",
		Short: "List analytics properties for the current project.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForProject("")
			if err != nil {
				return err
			}
			service := analytics.New(client)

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
			options := []analytics.ListPropertiesOption{}
			if app.AnyFlagChanged(cmd, "queries", "filter", "where", "sort-asc", "sort-desc", "limit", "offset", "cursor-after", "cursor-before", "select") {
				options = append(options, service.WithListPropertiesQueries(app.StringSlice(queries)))
			}
			if cmd.Flags().Changed("search") {
				options = append(options, service.WithListPropertiesSearch(search))
			}
			if cmd.Flags().Changed("total") {
				options = append(options, service.WithListPropertiesTotal(total))
			}

			result, err := service.ListProperties(options...)
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringArrayVar(&queries, "queries", nil, "Array of query strings generated using the Query class provided by the SDK. Learn more about queries (https://appwrite.io/docs/queries). Maximum of 100 queries are allowed, each 4096 characters long. You may filter on the following attributes: name, domain, enabled, type. Repeat the flag for each value.")
	cmd.Flags().StringVar(&search, "search", "", "Search term to filter your list results. Matches the property ID, name and domain. Max length: 256 chars.")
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

func newAnalyticsCreatePropertyCommand() *cobra.Command {
	var propertyId string
	var name string
	var domain string
	var enabled bool
	var allowedOrigins []string
	var identifyUsers bool
	var typeArg string

	cmd := &cobra.Command{
		Use:   "create-property",
		Short: "Create a new analytics property to track a website or application.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForProject("")
			if err != nil {
				return err
			}
			service := analytics.New(client)

			// An unset flag must be omitted, not sent as its zero value.
			options := []analytics.CreatePropertyOption{}
			if cmd.Flags().Changed("domain") {
				options = append(options, service.WithCreatePropertyDomain(domain))
			}
			if cmd.Flags().Changed("enabled") {
				options = append(options, service.WithCreatePropertyEnabled(enabled))
			}
			if cmd.Flags().Changed("allowed-origins") {
				options = append(options, service.WithCreatePropertyAllowedOrigins(app.StringSlice(allowedOrigins)))
			}
			if cmd.Flags().Changed("identify-users") {
				options = append(options, service.WithCreatePropertyIdentifyUsers(identifyUsers))
			}
			if cmd.Flags().Changed("type") {
				options = append(options, service.WithCreatePropertyType(typeArg))
			}

			result, err := service.CreateProperty(propertyId, name, options...)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&propertyId, "property-id", "", "Unique ID. Choose a custom ID or generate a random ID with `ID.unique()`. Max length is 36 chars.")
	_ = cmd.MarkFlagRequired("property-id")
	cmd.Flags().StringVar(&name, "name", "", "Human-readable name for this property.")
	_ = cmd.MarkFlagRequired("name")
	cmd.Flags().StringVar(&domain, "domain", "", "Primary domain to track (e.g. example.com). May be empty for mobile and agent properties.")
	cmd.Flags().BoolVar(&enabled, "enabled", false, "Whether the property accepts events. Events sent to a disabled property are rejected as not found.")
	cmd.Flags().Lookup("enabled").NoOptDefVal = "true"
	cmd.Flags().StringArrayVar(&allowedOrigins, "allowed-origins", nil, "Allowed origins for tracking. Use [\"*\"] to allow all. Repeat the flag for each value.")
	cmd.Flags().BoolVar(&identifyUsers, "identify-users", false, "Record the signed-in user's ID on events sent from a client session, so traffic can be broken down and counted by user. Off by default.")
	cmd.Flags().Lookup("identify-users").NoOptDefVal = "true"
	cmd.Flags().StringVar(&typeArg, "type", "", "Kind of product this property tracks. Only changes which panels the dashboard shows; ingestion accepts the same events for every type.")
	return cmd
}

func newAnalyticsGetPropertyCommand() *cobra.Command {
	var propertyId string

	cmd := &cobra.Command{
		Use:   "get-property",
		Short: "Get an analytics property by ID.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForProject("")
			if err != nil {
				return err
			}
			service := analytics.New(client)

			result, err := service.GetProperty(propertyId)
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&propertyId, "property-id", "", "Analytics property unique ID.")
	_ = cmd.MarkFlagRequired("property-id")
	return cmd
}

func newAnalyticsUpdatePropertyCommand() *cobra.Command {
	var propertyId string
	var name string
	var domain string
	var enabled bool
	var allowedOrigins []string
	var identifyUsers bool
	var typeArg string

	cmd := &cobra.Command{
		Use:   "update-property",
		Short: "Update an analytics property. Only the attributes you pass are changed; omitted attributes keep their current value.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForProject("")
			if err != nil {
				return err
			}
			service := analytics.New(client)

			// An unset flag must be omitted, not sent as its zero value.
			options := []analytics.UpdatePropertyOption{}
			if cmd.Flags().Changed("name") {
				options = append(options, service.WithUpdatePropertyName(name))
			}
			if cmd.Flags().Changed("domain") {
				options = append(options, service.WithUpdatePropertyDomain(domain))
			}
			if cmd.Flags().Changed("enabled") {
				options = append(options, service.WithUpdatePropertyEnabled(enabled))
			}
			if cmd.Flags().Changed("allowed-origins") {
				options = append(options, service.WithUpdatePropertyAllowedOrigins(app.StringSlice(allowedOrigins)))
			}
			if cmd.Flags().Changed("identify-users") {
				options = append(options, service.WithUpdatePropertyIdentifyUsers(identifyUsers))
			}
			if cmd.Flags().Changed("type") {
				options = append(options, service.WithUpdatePropertyType(typeArg))
			}

			result, err := service.UpdateProperty(propertyId, options...)
			if err != nil {
				return sdk.WrapMutationError("PATCH", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&propertyId, "property-id", "", "Analytics property unique ID.")
	_ = cmd.MarkFlagRequired("property-id")
	cmd.Flags().StringVar(&name, "name", "", "Human-readable name for this property.")
	cmd.Flags().StringVar(&domain, "domain", "", "Primary domain to track (e.g. example.com). Pass an empty string to clear it.")
	cmd.Flags().BoolVar(&enabled, "enabled", false, "Whether the property accepts events. Events sent to a disabled property are rejected as not found.")
	cmd.Flags().Lookup("enabled").NoOptDefVal = "true"
	cmd.Flags().StringArrayVar(&allowedOrigins, "allowed-origins", nil, "Allowed origins for tracking. Use [\"*\"] to allow all. On a property linked to a site, Appwrite manages this list: it is rewritten from the site's production domains whenever they change. Repeat the flag for each value.")
	cmd.Flags().BoolVar(&identifyUsers, "identify-users", false, "Record the signed-in user's ID on events sent from a client session, so traffic can be broken down and counted by user.")
	cmd.Flags().Lookup("identify-users").NoOptDefVal = "true"
	cmd.Flags().StringVar(&typeArg, "type", "", "Kind of product this property tracks. Only changes which panels the dashboard shows; stored events are kept.")
	return cmd
}

func newAnalyticsDeletePropertyCommand() *cobra.Command {
	var propertyId string

	cmd := &cobra.Command{
		Use:   "delete-property",
		Short: "Delete an analytics property along with every event and session collected for it. This cannot be undone.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForProject("")
			if err != nil {
				return err
			}
			service := analytics.New(client)

			result, err := service.DeleteProperty(propertyId)
			if err != nil {
				return sdk.WrapMutationError("DELETE", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&propertyId, "property-id", "", "Analytics property unique ID.")
	_ = cmd.MarkFlagRequired("property-id")
	return cmd
}

func newAnalyticsListAnnotationsCommand() *cobra.Command {
	var propertyId string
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
		Use:   "list-annotations",
		Short: "List the annotations of an analytics property. Filter on `date` to fetch the annotations inside a chart's time range.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForProject("")
			if err != nil {
				return err
			}
			service := analytics.New(client)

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
			options := []analytics.ListAnnotationsOption{}
			if app.AnyFlagChanged(cmd, "queries", "filter", "where", "sort-asc", "sort-desc", "limit", "offset", "cursor-after", "cursor-before", "select") {
				options = append(options, service.WithListAnnotationsQueries(app.StringSlice(queries)))
			}
			if cmd.Flags().Changed("total") {
				options = append(options, service.WithListAnnotationsTotal(total))
			}

			result, err := service.ListAnnotations(propertyId, options...)
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&propertyId, "property-id", "", "Analytics property unique ID.")
	_ = cmd.MarkFlagRequired("property-id")
	cmd.Flags().StringArrayVar(&queries, "queries", nil, "Array of query strings generated using the Query class provided by the SDK. Learn more about queries (https://appwrite.io/docs/queries). Maximum of 100 queries are allowed, each 4096 characters long. You may filter on the following attributes: date. Repeat the flag for each value.")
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

func newAnalyticsCreateAnnotationCommand() *cobra.Command {
	var propertyId string
	var annotationId string
	var date string
	var content string

	cmd := &cobra.Command{
		Use:   "create-annotation",
		Short: "Create an annotation that marks a point in time on an analytics property's charts.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForProject("")
			if err != nil {
				return err
			}
			service := analytics.New(client)

			result, err := service.CreateAnnotation(propertyId, annotationId, date, content)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&propertyId, "property-id", "", "Analytics property unique ID.")
	_ = cmd.MarkFlagRequired("property-id")
	cmd.Flags().StringVar(&annotationId, "annotation-id", "", "Unique ID. Choose a custom ID or generate a random ID with `ID.unique()`. Max length is 36 chars.")
	_ = cmd.MarkFlagRequired("annotation-id")
	cmd.Flags().StringVar(&date, "date", "", "Point in time the annotation marks, in ISO 8601 (https://www.iso.org/iso-8601-date-and-time-format.html) format.")
	_ = cmd.MarkFlagRequired("date")
	cmd.Flags().StringVar(&content, "content", "", "Annotation text. Max length: 512 chars.")
	_ = cmd.MarkFlagRequired("content")
	return cmd
}

func newAnalyticsGetAnnotationCommand() *cobra.Command {
	var propertyId string
	var annotationId string

	cmd := &cobra.Command{
		Use:   "get-annotation",
		Short: "Get an analytics annotation by ID.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForProject("")
			if err != nil {
				return err
			}
			service := analytics.New(client)

			result, err := service.GetAnnotation(propertyId, annotationId)
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&propertyId, "property-id", "", "Analytics property unique ID.")
	_ = cmd.MarkFlagRequired("property-id")
	cmd.Flags().StringVar(&annotationId, "annotation-id", "", "Annotation unique ID.")
	_ = cmd.MarkFlagRequired("annotation-id")
	return cmd
}

func newAnalyticsUpdateAnnotationCommand() *cobra.Command {
	var propertyId string
	var annotationId string
	var date string
	var content string

	cmd := &cobra.Command{
		Use:   "update-annotation",
		Short: "Update an analytics annotation. Only the attributes you pass are changed; omitted attributes keep their current value.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForProject("")
			if err != nil {
				return err
			}
			service := analytics.New(client)

			// An unset flag must be omitted, not sent as its zero value.
			options := []analytics.UpdateAnnotationOption{}
			if cmd.Flags().Changed("date") {
				options = append(options, service.WithUpdateAnnotationDate(date))
			}
			if cmd.Flags().Changed("content") {
				options = append(options, service.WithUpdateAnnotationContent(content))
			}

			result, err := service.UpdateAnnotation(propertyId, annotationId, options...)
			if err != nil {
				return sdk.WrapMutationError("PATCH", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&propertyId, "property-id", "", "Analytics property unique ID.")
	_ = cmd.MarkFlagRequired("property-id")
	cmd.Flags().StringVar(&annotationId, "annotation-id", "", "Annotation unique ID.")
	_ = cmd.MarkFlagRequired("annotation-id")
	cmd.Flags().StringVar(&date, "date", "", "Point in time the annotation marks, in ISO 8601 (https://www.iso.org/iso-8601-date-and-time-format.html) format.")
	cmd.Flags().StringVar(&content, "content", "", "Annotation text. Max length: 512 chars.")
	return cmd
}

func newAnalyticsDeleteAnnotationCommand() *cobra.Command {
	var propertyId string
	var annotationId string

	cmd := &cobra.Command{
		Use:   "delete-annotation",
		Short: "Delete an analytics annotation.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForProject("")
			if err != nil {
				return err
			}
			service := analytics.New(client)

			result, err := service.DeleteAnnotation(propertyId, annotationId)
			if err != nil {
				return sdk.WrapMutationError("DELETE", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&propertyId, "property-id", "", "Analytics property unique ID.")
	_ = cmd.MarkFlagRequired("property-id")
	cmd.Flags().StringVar(&annotationId, "annotation-id", "", "Annotation unique ID.")
	_ = cmd.MarkFlagRequired("annotation-id")
	return cmd
}

func newAnalyticsCreateEventCommand() *cobra.Command {
	var propertyId string
	var name string
	var url string
	var domain string
	var referrer string
	var screenWidth int
	var sessionHash string
	var scrollDepth int
	var engagementTime int
	var props []string
	var userId string
	var ip string
	var userAgent string
	var interactive bool

	cmd := &cobra.Command{
		Use:   "create-event",
		Short: "Send a tracking event from a browser, native app, or server-side SDK.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForProject("")
			if err != nil {
				return err
			}
			service := analytics.New(client)

			// An unset flag must be omitted, not sent as its zero value.
			options := []analytics.CreateEventOption{}
			if cmd.Flags().Changed("domain") {
				options = append(options, service.WithCreateEventDomain(domain))
			}
			if cmd.Flags().Changed("referrer") {
				options = append(options, service.WithCreateEventReferrer(referrer))
			}
			if cmd.Flags().Changed("screen-width") {
				options = append(options, service.WithCreateEventScreenWidth(screenWidth))
			}
			if cmd.Flags().Changed("session-hash") {
				options = append(options, service.WithCreateEventSessionHash(sessionHash))
			}
			if cmd.Flags().Changed("scroll-depth") {
				options = append(options, service.WithCreateEventScrollDepth(scrollDepth))
			}
			if cmd.Flags().Changed("engagement-time") {
				options = append(options, service.WithCreateEventEngagementTime(engagementTime))
			}
			if cmd.Flags().Changed("props") {
				options = append(options, service.WithCreateEventProps(app.StringSlice(props)))
			}
			if cmd.Flags().Changed("user-id") {
				options = append(options, service.WithCreateEventUserId(userId))
			}
			if cmd.Flags().Changed("ip") {
				options = append(options, service.WithCreateEventIp(ip))
			}
			if cmd.Flags().Changed("user-agent") {
				options = append(options, service.WithCreateEventUserAgent(userAgent))
			}
			if cmd.Flags().Changed("interactive") {
				options = append(options, service.WithCreateEventInteractive(interactive))
			}

			result, err := service.CreateEvent(propertyId, name, url, options...)
			if err != nil {
				return sdk.WrapMutationError("POST", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&propertyId, "property-id", "", "Analytics property ID.")
	_ = cmd.MarkFlagRequired("property-id")
	cmd.Flags().StringVar(&name, "name", "", "Event name. \"pageview\" and \"screen_view\" are counted as views, every other name is a custom event.")
	_ = cmd.MarkFlagRequired("name")
	cmd.Flags().StringVar(&url, "url", "", "Full page URL or screen identifier.")
	_ = cmd.MarkFlagRequired("url")
	cmd.Flags().StringVar(&domain, "domain", "", "Hostname (e.g. example.com).")
	cmd.Flags().StringVar(&referrer, "referrer", "", "Referrer URL.")
	cmd.Flags().IntVar(&screenWidth, "screen-width", 0, "Viewport width in CSS pixels.")
	cmd.Flags().StringVar(&sessionHash, "session-hash", "", "Optional session hash (provided by SDK).")
	cmd.Flags().IntVar(&scrollDepth, "scroll-depth", 0, "Scroll depth percentage 0-100.")
	cmd.Flags().IntVar(&engagementTime, "engagement-time", 0, "Engagement time in seconds, 0-4294967295.")
	cmd.Flags().StringArrayVar(&props, "props", nil, "Custom string properties as a flat key=value list (max 32 entries, alternating key,value). Repeat the flag for each value.")
	cmd.Flags().StringVar(&userId, "user-id", "", "Override user ID. Pass an opaque ID, not personal data such as an email. Requires API-key auth with analytics.write scope.")
	cmd.Flags().StringVar(&ip, "ip", "", "Override IP address. Requires API-key auth with analytics.write scope.")
	cmd.Flags().StringVar(&userAgent, "user-agent", "", "Override user agent. Requires API-key auth with analytics.write scope.")
	cmd.Flags().BoolVar(&interactive, "interactive", false, "Whether this event is a visitor interaction that ends a bounce. Set false for telemetry such as heartbeats or background syncs. Defaults to true for custom events and false for the automatic engagement, scroll and app lifecycle events. Ignored for views.")
	cmd.Flags().Lookup("interactive").NoOptDefVal = "true"
	return cmd
}

func newAnalyticsListMetricsCommand() *cobra.Command {
	var propertyId string
	var queries []string
	var interval string
	var dimensions []string
	var propKey string
	var dateRange string
	var startAt string
	var endAt string
	var limit int
	var total bool
	var filter []string
	var where []string
	var sortAsc []string
	var sortDesc []string
	var cursorAfter string
	var cursorBefore string

	cmd := &cobra.Command{
		Use:   "list-metrics",
		Short: "Read analytics metrics (visitors, sessions, pageviews, events, bounceRate, …) for a property over a date range.\n\nThree response shapes, chosen by `dimensions[]` and `interval`:\n- Neither: one row aggregating the whole window, with `value` and `date` null. Only this shape carries `visits`, `bounceRate`, `visitDuration`, `viewsPerVisit`, `scrollDepth` and `engagementTime`.\n- `dimensions[]`: one row per dimension value, ranked by visitors, with `value` set and `date` null.\n- `interval`: one row per time bucket in chronological order, with `date` set and `value` null.\n\n`pageviews` is carried by the flat aggregate and by `interval`, but not by a breakdown.\n\n`userId` and `users` cover identified traffic only: events sent with an API key's `userId`, or from a signed-in session on a property with `identifyUsers` on. A `userId` breakdown leaves out anonymous events; returned values are the project's user IDs.\n\nCustom event props: `dimensions[]=props` ranks the prop keys seen in the window, and adding `propKey` ranks the values of that one key. `queries[]` filters on a prop's value with the `props.<key>` attribute, e.g. `Query.equal(\"props.plan\", [\"pro\"])`.\n\nCombining `dimensions[]` with `interval` is not supported yet. `queries[]` filters the underlying events using standard Utopia query syntax.",
		Args:  app.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := app.ClientForProject("")
			if err != nil {
				return err
			}
			service := analytics.New(client)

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
				CursorAfter:  app.FlagString(cmd, "cursor-after", cursorAfter),
				CursorBefore: app.FlagString(cmd, "cursor-before", cursorBefore),
			})
			if err != nil {
				return err
			}

			// An unset flag must be omitted, not sent as its zero value.
			options := []analytics.ListMetricsOption{}
			if app.AnyFlagChanged(cmd, "queries", "filter", "where", "sort-asc", "sort-desc", "limit", "offset", "cursor-after", "cursor-before", "select") {
				options = append(options, service.WithListMetricsQueries(app.StringSlice(queries)))
			}
			if cmd.Flags().Changed("interval") {
				options = append(options, service.WithListMetricsInterval(interval))
			}
			if cmd.Flags().Changed("dimensions") {
				options = append(options, service.WithListMetricsDimensions(app.StringSlice(dimensions)))
			}
			if cmd.Flags().Changed("prop-key") {
				options = append(options, service.WithListMetricsPropKey(propKey))
			}
			if cmd.Flags().Changed("date-range") {
				options = append(options, service.WithListMetricsDateRange(dateRange))
			}
			if cmd.Flags().Changed("start-at") {
				options = append(options, service.WithListMetricsStartAt(startAt))
			}
			if cmd.Flags().Changed("end-at") {
				options = append(options, service.WithListMetricsEndAt(endAt))
			}
			if cmd.Flags().Changed("limit") {
				options = append(options, service.WithListMetricsLimit(limit))
			}
			if cmd.Flags().Changed("total") {
				options = append(options, service.WithListMetricsTotal(total))
			}

			result, err := service.ListMetrics(propertyId, options...)
			if err != nil {
				return sdk.WrapMutationError("GET", err)
			}

			return app.Render(result)
		},
	}

	cmd.Flags().StringVar(&propertyId, "property-id", "", "Analytics property unique ID.")
	_ = cmd.MarkFlagRequired("property-id")
	cmd.Flags().StringArrayVar(&queries, "queries", nil, "Up to 10 filter queries in Utopia syntax. Allowed attributes: country, region, city, browser, browserVersion, operatingSystem, operatingSystemVersion, device, screenSize, referrerSource, channel, utmSource, utmMedium, utmCampaign, utmContent, utmTerm, page, hostname, trafficType, botName, botCategory, userId, eventName, and `props.<key>` for a custom prop. page, userId, eventName and `props.<key>` are only accepted alongside `interval`, or with a breakdown on a dimension other than entryPage, exitPage. Allowed methods: equal, notEqual, contains, startsWith, endsWith. Example: `queries[]={\"method\":\"equal\",\"attribute\":\"country\",\"values\":[\"US\"]}`, which the SDKs build with `Query.equal(\"country\", [\"US\"])`. Repeat the flag for each value.")
	cmd.Flags().StringVar(&interval, "interval", "", "Time bucket size. Omit (null) for a flat aggregate over the whole window. Allowed: 1h, 1d, 1w, 1m.")
	cmd.Flags().StringArrayVar(&dimensions, "dimensions", nil, "Dimension to break the metrics down by. One at most for now; the parameter is a list so that cap can be raised without a breaking change. Allowed: country, region, city, browser, browserVersion, operatingSystem, operatingSystemVersion, device, screenSize, referrerSource, channel, utmSource, utmMedium, utmCampaign, utmContent, utmTerm, page, hostname, entryPage, exitPage, trafficType, botName, botCategory, userId, eventName, props. Repeat the flag for each value.")
	cmd.Flags().StringVar(&propKey, "prop-key", "", "Custom prop key whose values to rank, with `dimensions[]=props`. Omit to rank the prop keys themselves.")
	cmd.Flags().StringVar(&dateRange, "date-range", "", "Date range shorthand: `<N>h`, `<N>d`, `<N>w`, `<N>m` or `<N>mo` (calendar months), or `all` for everything the plan retains. Ignored when you pass `startAt`; with `endAt` alone, the range ends at `endAt`. The response echoes the window read in `startAt` and `endAt`.")
	cmd.Flags().StringVar(&startAt, "start-at", "", "Explicit window start in ISO 8601. Defaults to endAt minus dateRange.")
	cmd.Flags().StringVar(&endAt, "end-at", "", "Explicit window end in ISO 8601. Defaults to the current time.")
	cmd.Flags().IntVar(&limit, "limit", 0, "Maximum number of ranked values to return.")
	cmd.Flags().BoolVar(&total, "total", false, "When set to false, the total count returned will be 0 and will not be calculated.")
	cmd.Flags().Lookup("total").NoOptDefVal = "true"
	cmd.Flags().StringArrayVar(&filter, "filter", nil, "Filter using a simple comparison expression. Repeat for multiple filters. Supports field=value, field!=value, field>value, field>=value, field<value, and field<=value.")
	cmd.Flags().StringArrayVar(&where, "where", nil, "Deprecated. Use --filter instead. Filter using a simple comparison expression. Repeat for multiple filters.")
	cmd.Flags().StringArrayVar(&sortAsc, "sort-asc", nil, "Sort results by an attribute in ascending order. Repeat for multiple sort fields.")
	cmd.Flags().StringArrayVar(&sortDesc, "sort-desc", nil, "Sort results by an attribute in descending order. Repeat for multiple sort fields.")
	cmd.Flags().StringVar(&cursorAfter, "cursor-after", "", "Return results after this cursor ID.")
	cmd.Flags().StringVar(&cursorBefore, "cursor-before", "", "Return results before this cursor ID.")
	return cmd
}
