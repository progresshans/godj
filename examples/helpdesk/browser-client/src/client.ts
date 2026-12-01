// Code generated from OpenAPI by GoDj. DO NOT EDIT.

export interface paths {
    "/api/labels/": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List category labels
         * @description Returns labels in ID order within the assigned category. Count is the matching total before pagination. Search is a literal case-insensitive name substring; empty means no filter. Unknown/duplicate parameters, invalid encoding, NUL and query strings over 2048 bytes return 400. Authentication and permission precede query parsing. Current account authority, count and items share one read snapshot.
         */
        get: operations["helpdesk:label-list"];
        put?: never;
        /**
         * Create a category label
         * @description Authentication, permission and CSRF precede parsing. Name is trimmed, required and at most 64 Unicode code points after trim. Category is assigned by the server and cannot be supplied, as cannot id. Names are unique only within that category using the database's exact equality. Category membership and the complete (category, name) candidate are checked in the write transaction. A confirmed conflict rolls back the write; execution failures and uncertain outcomes remain errors. PUT requires name; PATCH preserves omitted name and an empty object returns the existing scoped label.
         */
        post: operations["helpdesk:label-create"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/labels/{id}/": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Read a category label */
        get: operations["helpdesk:label-detail"];
        /**
         * Update a category label
         * @description Authentication, permission and CSRF precede parsing. Name is trimmed, required and at most 64 Unicode code points after trim. Category is assigned by the server and cannot be supplied, as cannot id. Names are unique only within that category using the database's exact equality. Category membership and the complete (category, name) candidate are checked in the write transaction. A confirmed conflict rolls back the write; execution failures and uncertain outcomes remain errors. PUT requires name; PATCH preserves omitted name and an empty object returns the existing scoped label.
         */
        put: operations["helpdesk:label-update"];
        post?: never;
        /**
         * Delete a category label
         * @description Deletes the scoped label and its ticket links in one coordinated transaction. Its category, tickets and links to other labels remain. Authentication, CSRF and permission precede lookup.
         */
        delete: operations["helpdesk:label-delete"];
        options?: never;
        head?: never;
        /**
         * Partially update a category label
         * @description Authentication, permission and CSRF precede parsing. Name is trimmed, required and at most 64 Unicode code points after trim. Category is assigned by the server and cannot be supplied, as cannot id. Names are unique only within that category using the database's exact equality. Category membership and the complete (category, name) candidate are checked in the write transaction. A confirmed conflict rolls back the write; execution failures and uncertain outcomes remain errors. PUT requires name; PATCH preserves omitted name and an empty object returns the existing scoped label.
         */
        patch: operations["helpdesk:label-patch"];
        trace?: never;
    };
    "/api/labels/ensure/": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Find or create a category label
         * @description Authentication, both add and view permissions, and CSRF precede parsing. Accepts the same normalized name as ordinary creation; category and id remain server-owned. Query parameters are rejected. The current assigned category is checked in the parent transaction. An exact (category, name) match returns 200 with created=false; a new label returns 201 with created=true only after the row and its single add audit event commit together. Reuse does not append an audit event. A concurrent native unique conflict is rolled back to a savepoint before one fresh lookup. Output, audit, cancellation and uncertain transaction failures do not publish a result or trigger automatic retries. Ordinary creation continues to reject duplicates.
         */
        post: operations["helpdesk:label-ensure"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/labels/usage/": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Read label usage
         * @description Labels in the application's category, ordered by label ID, including labels with no tickets. Counts and numeric metrics include only linked tickets in the same category. total counts tickets, open counts tickets that are not closed, and closed is total minus open. expected_cost_total and elapsed_total are sums; effort_average is the mean of present effort values. adjusted_cost_total sums expected_cost * factor + delta for each ticket with a cost. Exact Decimal strings preserve every result digit without changing stored values. factor defaults to 1 and accepts up to 2 whole digits and 4 decimal places; delta defaults to 0 and accepts up to 12 whole digits and 2 decimal places. Missing costs stay null even when factor is zero, and delta is never applied to missing costs. adjusted_elapsed_total sums elapsed * elapsed_factor / elapsed_divisor for each ticket with elapsed time. Exact fractions are retained through each calculation and the sum, then the final total is rounded to the nearest microsecond with ties to even. Each intermediate Duration must remain within the full model range; any invalid or unrepresentable result fails the whole response. elapsed_factor and elapsed_divisor default to 1, each allowing up to 2 whole digits and 4 decimal places. The divisor must be strictly positive; the factor may be zero or negative. Missing elapsed times stay null, including with a zero factor. Stored elapsed times are unchanged. Parameters use canonical Decimal strings without exponent, plus sign, leading zeros or fractional trailing zeros; negative zero is accepted except for elapsed_divisor. Missing numeric values, including empty relationships, are null. usage accepts all, used or unused, defaulting to all; used means at least one in-category ticket. p is a canonical positive page number. Pages contain at most 20 labels; total_labels counts matching labels before pagination, including empty and past-end pages. Category, count and rows share one read snapshot. Both ViewLabel and ViewTicket are required before parsing or lookup. Unknown/duplicate parameters, malformed encoding, empty values and queries longer than 128 bytes are rejected.
         */
        get: operations["helpdesk:label-usage"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/tickets/": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List tickets
         * @description Returns at most 20 tickets in the application's selected category, ordered by ascending identifier. The response is a bare array with a shared 65536-value budget; the 1 MiB byte, depth 16 and per-container limits still apply. Search matches the subject or stored external JSON text; source matches the value at external_payload.source. Nonempty filters combine with AND. Empty values omit the filter. Case and non-string JSON text conversion follow the selected database. Unknown or duplicate parameters, malformed encoding, invalid UTF-8, NUL, values over 64 UTF-8 bytes, and query strings over 2048 bytes return 400. Authentication and view permission checks run before parsing.
         */
        get: operations["helpdesk:ticket-list"];
        put?: never;
        /**
         * Create a ticket
         * @description The application assigns the selected category and checks its existence within the create transaction. Authentication, CSRF when required, and permission checks precede body parsing. Structural input validation precedes the category lookup; uniqueness checks follow it in the same transaction. External_payload_digest is a server-owned SHA-256 of the stored JSON, returned as padded base64 or null and rejected in requests. Existing rows retain null until a real ticket scalar write refreshes the digest; read and no-op requests preserve it. SQL null payload has no digest, while a stored JSON null has its own digest.
         */
        post: operations["helpdesk:ticket-create"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/tickets/{id}/": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Retrieve a ticket and its category
         * @description The identifier must be positive. The selected category is fixed by the application. Viewing a ticket includes its category identity and name; a separate category-view permission is not required. Authentication and permission checks precede the joined lookup. Labels are positive label identifiers in the selected category, sorted by identifier; viewing this owned relation does not require the standalone label-view permission.
         */
        get: operations["helpdesk:ticket-detail"];
        /**
         * Update a ticket
         * @description Authentication, CSRF when required, and change permission checks precede body parsing. A nonpositive identifier returns 404. Structural input validation precedes the target lookup. Uniqueness checks follow the authorized target lookup and exclude the current ticket. Non-null external references are unique across all tickets; SQL null references are distinct. Duplicate input returns 400 validation_error with external_reference/unique; a concurrent storage conflict uses __all__/unique and rolls back the update. The target must belong to the application's selected category. The current row lookup and update share one transaction. Generated id and assigned category cannot be supplied. ChangeTicket and ViewLabel are required before parsing. Omitted labels preserve membership in both PUT and PATCH; an explicit empty array clears it. Null and non-integer members are rejected. Positive labels must all belong to the selected category. The complete desired set and admitted permissions are rechecked in the scalar write transaction. Retained links keep their identities. Omitted nullable fields preserve their stored values; explicit null clears them. Reviewed accepts only JSON true, false, or null. Service_on accepts ISO calendar, compact and week dates and returns YYYY-MM-DD without a clock or timezone. Service_at returns HH:MM:SS with six fractional digits when nonzero; omitted values are preserved and null clears the clock.
         */
        put: operations["helpdesk:ticket-update"];
        post?: never;
        /**
         * Delete a ticket
         * @description Deletes the scoped ticket and its label links in one coordinated transaction, retaining labels. An existing ServiceReport blocks the entire operation before any link is deleted. A confirmed protection returns 400 with __all__/protected; storage failures and uncertain outcomes remain errors. Authentication, CSRF and permission checks precede lookup.
         */
        delete: operations["helpdesk:ticket-delete"];
        options?: never;
        head?: never;
        /**
         * Partially update a ticket
         * @description Authentication, CSRF when required, and change permission checks precede body parsing. A nonpositive identifier returns 404. Structural input validation precedes the target lookup. Uniqueness checks follow the authorized target lookup and exclude the current ticket. Non-null external references are unique across all tickets; SQL null references are distinct. Duplicate input returns 400 validation_error with external_reference/unique; a concurrent storage conflict uses __all__/unique and rolls back the update. The target must belong to the application's selected category. The current row lookup and update share one transaction. Generated id and assigned category cannot be supplied. ChangeTicket and ViewLabel are required before parsing. Omitted labels preserve membership in both PUT and PATCH; an explicit empty array clears it. Null and non-integer members are rejected. Positive labels must all belong to the selected category. The complete desired set and admitted permissions are rechecked in the scalar write transaction. Retained links keep their identities. Omitted nullable fields preserve their stored values; explicit null clears them. Reviewed accepts only JSON true, false, or null. Service_on accepts ISO calendar, compact and week dates and returns YYYY-MM-DD without a clock or timezone. Service_at returns HH:MM:SS with six fractional digits when nonzero; omitted values are preserved and null clears the clock.
         */
        patch: operations["helpdesk:ticket-patch"];
        trace?: never;
    };
    "/api/tickets/bulk/": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Create several tickets
         * @description Creates every ticket, its selected label links and one add audit per ticket in one transaction. Authentication, required CSRF and add/label-view admission precede parsing. Category and labels are rechecked in the write transaction; all candidate uniqueness checks precede the native bulk INSERTs. A rejection or failed audit rolls back the entire request. Results retain input order and contain stored JSON with its server-owned digest. There is no conflict-ignore, partial success or automatic retry. An uncertain commit remains an execution error. Query parameters are rejected. Field diagnostics carry a zero-based index parameter; an integer-array field position uses item_index; a concurrent storage conflict uses __all__/unique without guessing a row. If diagnostics exceed the bounded response budget, __all__/too_many_errors rejects the complete request without listing partial diagnostics.
         */
        post: operations["helpdesk:ticket-bulk-create"];
        delete?: never;
        options?: never;
        head?: never;
        /**
         * Update several tickets
         * @description Updates every selected ticket, its supplied label membership and each actual change audit in one transaction. Authentication, required CSRF and change/label-view admission precede parsing. IDs must be unique and positive; every selected ticket must exist in the current category or the complete request returns 404 without identifying a missing or foreign row. Each row supplies its own partial field selection; omission preserves stored values, explicit null clears nullable fields and an empty labels array clears membership. An id-only row returns the existing ticket without an UPDATE or audit. Complete candidate and uniqueness validation precedes native bulk UPDATE groups. Each group retains the category predicate and must match all of its rows. A failure in any later batch, label write, stored output or audit rolls back the entire request. Results retain input order and use stored JSON and its server-owned digest. No partial success, conflict-ignore or automatic retry is supported; uncertain commits remain execution errors. Query parameters and client-supplied category/digest are rejected. Indexed diagnostics use a zero-based index parameter; concurrent storage conflicts use __all__/unique without guessing a row. The input does not provide a revision precondition: supplied fields replace their values at the transaction's current state.
         */
        patch: operations["helpdesk:ticket-bulk-update"];
        trace?: never;
    };
    "/api/tickets/deadline-calendar/": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Group ticket deadlines by a calendar period in an explicit time zone
         * @description Read-only deadline groups in the application's current category. period is day, week, month, quarter or year and defaults to day; weeks begin on Monday and quarters on January, April, July or October 1. time_zone is an exact IANA name or alias from the pinned database and defaults to UTC. period_start is the Gregorian start date in that time zone; date bounds use the same local calendar. DST, non-hour offsets and historical rules do not change the meaning of stored instants. first_due_at and last_due_at are the actual earliest and latest complete UTC instants in that period, with microsecond precision. total counts all tickets, open counts closed=false, and overdue counts only open tickets with due_at strictly before the required explicit as_of instant. Deadlines equal to as_of are not overdue. Missing deadlines form one null-start group with null instants and zero overdue; this group is last and is excluded by any date bound. Optional from_date and until_date select period_start inclusively, using canonical YYYY-MM-DD dates in years 0001..9999; they do not clip ticket deadlines within a period. They apply before counting groups and pagination; from_date must not follow until_date. as_of requires complete RFC 3339 text and an explicit offset and is normalized to UTC microseconds; the server clock is never substituted. p is a canonical positive page number, page_size is 20, and total_groups remains available on an empty page. Category, groups and total share one read snapshot. ViewTicket precedes parsing and all model reads. Unknown/duplicate parameters, empty values, malformed encoding and raw queries longer than 512 bytes are rejected. Invalid native temporal data or a local date outside years 0001..9999 fails the whole response, even when an aggregate date bound would hide that row. Tickets, relations, reports and audit remain unchanged.
         */
        get: operations["helpdesk:deadline-calendar"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/tickets/deadline-preview/": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Preview ticket deadline shifts at an explicit reference time
         * @description Read-only preview of due_at + shift and adjusted_due_at - as_of for tickets in the application's category. as_of is required RFC 3339 text with an explicit offset and complete clock; it is normalized to UTC microseconds, truncating additional fractional digits. No server clock is substituted. shift defaults to 00:00:00. shift and optional min_remaining use canonical normalized Duration strings: an optional nonzero signed day count followed by HH:MM:SS and six fractional digits when nonzero. Model day bounds are -999999999 through 999999999. min_remaining filters computed remaining durations before counting and pagination; omission includes unset deadlines. Missing due_at stays null in every computed result, including a zero shift. Results are ordered by remaining duration ascending, nulls last, then ticket ID. p is a canonical positive page number; at most 20 rows are returned, and total_tickets includes all matches before pagination. as_of, shift and min_remaining are returned explicitly. Category, count and rows share one read snapshot. ViewTicket precedes parsing and lookup. Unknown/duplicate parameters, malformed encoding, empty values and raw queries longer than 512 bytes are rejected. A valid input whose native arithmetic exceeds its backend or model range fails the whole response without changing stored data.
         */
        get: operations["helpdesk:deadline-preview"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/tickets/raise-priority/": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Raise selected ticket priorities
         * @description Raises Low (-1) to Normal (0) and Normal to Urgent (1) using the current stored value; SQL null becomes Normal. Urgent and legacy values outside these choices are preserved. Authentication, required CSRF and change/label-view permissions precede parsing. All unique positive IDs must exist in the current category. Current selection, category, priority, stored label integrity, output and actual-change audits are checked in one transaction; failure rolls back the complete command. Numeric rows use one native expression UPDATE and null rows use a separate constant UPDATE; the original priority and category stay in each predicate and every intended row must match. Response order follows the input. Unchanged rows produce no write, digest repair or audit. Changed rows synchronize their stored JSON digest. There is no automatic retry or partial success; uncertain outcomes remain errors. Query parameters, duplicate IDs, unknown fields and client-supplied priority values are rejected.
         */
        post: operations["helpdesk:ticket-raise-priority"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/tickets/service-preview/": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Preview UTC service schedules from ticket dates, times and elapsed durations
         * @description Read-only schedule preview for the application's category. service_start combines service_on and service_at in UTC; both must be present. adjusted_start adds shift, finish_at adds the stored elapsed duration, and deadline_slack is due_at minus finish_at. Missing date/time keeps the start and all dependent results null. Missing elapsed keeps finish_at and deadline_slack null; missing due_at keeps only deadline_slack null. Zero durations and midnight remain real values. No server clock, timezone inference or defaults for missing model values are used. shift defaults to 00:00:00 and uses canonical normalized Duration text: an optional nonzero signed day count followed by HH:MM:SS, with six fractional digits when nonzero. Optional min_start filters adjusted_start before counting and pagination; it requires complete RFC 3339 text with an explicit offset and is normalized to UTC microseconds, truncating additional fractional digits. Results sort by adjusted_start ascending, nulls last, then ticket ID. p is a canonical positive page number, page_size is 20 and total_tickets counts all matches. Category, count and rows share one read snapshot. ViewTicket precedes parsing and lookup. Unknown/duplicate parameters, malformed encoding, empty values and raw queries longer than 512 bytes are rejected. Invalid stored operands or arithmetic outside the backend/model range fail the whole response without changing data.
         */
        get: operations["helpdesk:service-preview"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/api/tickets/summary/": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Summarize tickets by priority
         * @description Groups tickets in the application's fixed category by their stored priority, retaining null and every legacy int64 value. raise_to_priority and raise_to_label preview one priority raise: null becomes Normal (0), Low (-1) becomes Normal, and Normal becomes Urgent (1); Urgent and legacy values are unchanged. would_change reports that difference. The preview is computed in the same read snapshot and does not authorize or execute a write. A later command reads the values then current. Total counts all tickets; open counts those whose closed flag is false, and closed is total minus open. open_basis_points is the integer part of (10000 * open / total), computed in the database after grouping; 100 basis points equals one percent. expected_cost_total is an exact canonical decimal string, effort_average is a finite binary64 number, and elapsed_total is a normalized duration string. Each metric excludes missing values and is null when no value is present; zero remains a value. Decimal totals can exceed the source field precision. Unrepresentable or non-finite metrics fail the response. min_open filters group counts and min_open_basis_points filters the derived open share from 0 through 10000, then results are ordered by open count descending and priority descending with null last. Pages contain at most 20 groups; total_groups is the count after filtering and before pagination, including on empty or past-end pages. Category identity/name, rows and total share one read snapshot per request. Separate page requests observe current state independently. This is a read-only operation without audit, ticket-body loading or digest repair. ViewTicket is the only business permission, checked before parsing and lookup. Query strings are limited to 128 bytes; unknown/duplicate parameters, empty values, malformed encoding and non-canonical decimal integers are rejected.
         */
        get: operations["helpdesk:ticket-summary"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        CategorySummary: {
            /** Format: int64 */
            id: bigint;
            name: string;
        };
        DeadlineCalendar: {
            /** Format: date-time */
            as_of: string;
            category: components["schemas"]["CategorySummary"];
            from_date: string | null;
            /** Format: int64 */
            page: bigint;
            /** Format: int64 */
            page_size: bigint;
            /** @enum {string} */
            period: "day" | "week" | "month" | "quarter" | "year";
            results: {
                first_due_at: string | null;
                last_due_at: string | null;
                /** Format: int64 */
                open: bigint;
                /** Format: int64 */
                overdue: bigint;
                period_start: string | null;
                /** Format: int64 */
                total: bigint;
            }[];
            /** @enum {string} */
            time_zone: "Africa/Abidjan" | "Africa/Accra" | "Africa/Addis_Ababa" | "Africa/Algiers" | "Africa/Asmara" | "Africa/Asmera" | "Africa/Bamako" | "Africa/Bangui" | "Africa/Banjul" | "Africa/Bissau" | "Africa/Blantyre" | "Africa/Brazzaville" | "Africa/Bujumbura" | "Africa/Cairo" | "Africa/Casablanca" | "Africa/Ceuta" | "Africa/Conakry" | "Africa/Dakar" | "Africa/Dar_es_Salaam" | "Africa/Djibouti" | "Africa/Douala" | "Africa/El_Aaiun" | "Africa/Freetown" | "Africa/Gaborone" | "Africa/Harare" | "Africa/Johannesburg" | "Africa/Juba" | "Africa/Kampala" | "Africa/Khartoum" | "Africa/Kigali" | "Africa/Kinshasa" | "Africa/Lagos" | "Africa/Libreville" | "Africa/Lome" | "Africa/Luanda" | "Africa/Lubumbashi" | "Africa/Lusaka" | "Africa/Malabo" | "Africa/Maputo" | "Africa/Maseru" | "Africa/Mbabane" | "Africa/Mogadishu" | "Africa/Monrovia" | "Africa/Nairobi" | "Africa/Ndjamena" | "Africa/Niamey" | "Africa/Nouakchott" | "Africa/Ouagadougou" | "Africa/Porto-Novo" | "Africa/Sao_Tome" | "Africa/Timbuktu" | "Africa/Tripoli" | "Africa/Tunis" | "Africa/Windhoek" | "America/Adak" | "America/Anchorage" | "America/Anguilla" | "America/Antigua" | "America/Araguaina" | "America/Argentina/Buenos_Aires" | "America/Argentina/Catamarca" | "America/Argentina/ComodRivadavia" | "America/Argentina/Cordoba" | "America/Argentina/Jujuy" | "America/Argentina/La_Rioja" | "America/Argentina/Mendoza" | "America/Argentina/Rio_Gallegos" | "America/Argentina/Salta" | "America/Argentina/San_Juan" | "America/Argentina/San_Luis" | "America/Argentina/Tucuman" | "America/Argentina/Ushuaia" | "America/Aruba" | "America/Asuncion" | "America/Atikokan" | "America/Atka" | "America/Bahia" | "America/Bahia_Banderas" | "America/Barbados" | "America/Belem" | "America/Belize" | "America/Blanc-Sablon" | "America/Boa_Vista" | "America/Bogota" | "America/Boise" | "America/Buenos_Aires" | "America/Cambridge_Bay" | "America/Campo_Grande" | "America/Cancun" | "America/Caracas" | "America/Catamarca" | "America/Cayenne" | "America/Cayman" | "America/Chicago" | "America/Chihuahua" | "America/Ciudad_Juarez" | "America/Coral_Harbour" | "America/Cordoba" | "America/Costa_Rica" | "America/Coyhaique" | "America/Creston" | "America/Cuiaba" | "America/Curacao" | "America/Danmarkshavn" | "America/Dawson" | "America/Dawson_Creek" | "America/Denver" | "America/Detroit" | "America/Dominica" | "America/Edmonton" | "America/Eirunepe" | "America/El_Salvador" | "America/Ensenada" | "America/Fort_Nelson" | "America/Fort_Wayne" | "America/Fortaleza" | "America/Glace_Bay" | "America/Godthab" | "America/Goose_Bay" | "America/Grand_Turk" | "America/Grenada" | "America/Guadeloupe" | "America/Guatemala" | "America/Guayaquil" | "America/Guyana" | "America/Halifax" | "America/Havana" | "America/Hermosillo" | "America/Indiana/Indianapolis" | "America/Indiana/Knox" | "America/Indiana/Marengo" | "America/Indiana/Petersburg" | "America/Indiana/Tell_City" | "America/Indiana/Vevay" | "America/Indiana/Vincennes" | "America/Indiana/Winamac" | "America/Indianapolis" | "America/Inuvik" | "America/Iqaluit" | "America/Jamaica" | "America/Jujuy" | "America/Juneau" | "America/Kentucky/Louisville" | "America/Kentucky/Monticello" | "America/Knox_IN" | "America/Kralendijk" | "America/La_Paz" | "America/Lima" | "America/Los_Angeles" | "America/Louisville" | "America/Lower_Princes" | "America/Maceio" | "America/Managua" | "America/Manaus" | "America/Marigot" | "America/Martinique" | "America/Matamoros" | "America/Mazatlan" | "America/Mendoza" | "America/Menominee" | "America/Merida" | "America/Metlakatla" | "America/Mexico_City" | "America/Miquelon" | "America/Moncton" | "America/Monterrey" | "America/Montevideo" | "America/Montreal" | "America/Montserrat" | "America/Nassau" | "America/New_York" | "America/Nipigon" | "America/Nome" | "America/Noronha" | "America/North_Dakota/Beulah" | "America/North_Dakota/Center" | "America/North_Dakota/New_Salem" | "America/Nuuk" | "America/Ojinaga" | "America/Panama" | "America/Pangnirtung" | "America/Paramaribo" | "America/Phoenix" | "America/Port-au-Prince" | "America/Port_of_Spain" | "America/Porto_Acre" | "America/Porto_Velho" | "America/Puerto_Rico" | "America/Punta_Arenas" | "America/Rainy_River" | "America/Rankin_Inlet" | "America/Recife" | "America/Regina" | "America/Resolute" | "America/Rio_Branco" | "America/Rosario" | "America/Santa_Isabel" | "America/Santarem" | "America/Santiago" | "America/Santo_Domingo" | "America/Sao_Paulo" | "America/Scoresbysund" | "America/Shiprock" | "America/Sitka" | "America/St_Barthelemy" | "America/St_Johns" | "America/St_Kitts" | "America/St_Lucia" | "America/St_Thomas" | "America/St_Vincent" | "America/Swift_Current" | "America/Tegucigalpa" | "America/Thule" | "America/Thunder_Bay" | "America/Tijuana" | "America/Toronto" | "America/Tortola" | "America/Vancouver" | "America/Virgin" | "America/Whitehorse" | "America/Winnipeg" | "America/Yakutat" | "America/Yellowknife" | "Antarctica/Casey" | "Antarctica/Davis" | "Antarctica/DumontDUrville" | "Antarctica/Macquarie" | "Antarctica/Mawson" | "Antarctica/McMurdo" | "Antarctica/Palmer" | "Antarctica/Rothera" | "Antarctica/South_Pole" | "Antarctica/Syowa" | "Antarctica/Troll" | "Antarctica/Vostok" | "Arctic/Longyearbyen" | "Asia/Aden" | "Asia/Almaty" | "Asia/Amman" | "Asia/Anadyr" | "Asia/Aqtau" | "Asia/Aqtobe" | "Asia/Ashgabat" | "Asia/Ashkhabad" | "Asia/Atyrau" | "Asia/Baghdad" | "Asia/Bahrain" | "Asia/Baku" | "Asia/Bangkok" | "Asia/Barnaul" | "Asia/Beirut" | "Asia/Bishkek" | "Asia/Brunei" | "Asia/Calcutta" | "Asia/Chita" | "Asia/Choibalsan" | "Asia/Chongqing" | "Asia/Chungking" | "Asia/Colombo" | "Asia/Dacca" | "Asia/Damascus" | "Asia/Dhaka" | "Asia/Dili" | "Asia/Dubai" | "Asia/Dushanbe" | "Asia/Famagusta" | "Asia/Gaza" | "Asia/Harbin" | "Asia/Hebron" | "Asia/Ho_Chi_Minh" | "Asia/Hong_Kong" | "Asia/Hovd" | "Asia/Irkutsk" | "Asia/Istanbul" | "Asia/Jakarta" | "Asia/Jayapura" | "Asia/Jerusalem" | "Asia/Kabul" | "Asia/Kamchatka" | "Asia/Karachi" | "Asia/Kashgar" | "Asia/Kathmandu" | "Asia/Katmandu" | "Asia/Khandyga" | "Asia/Kolkata" | "Asia/Krasnoyarsk" | "Asia/Kuala_Lumpur" | "Asia/Kuching" | "Asia/Kuwait" | "Asia/Macao" | "Asia/Macau" | "Asia/Magadan" | "Asia/Makassar" | "Asia/Manila" | "Asia/Muscat" | "Asia/Nicosia" | "Asia/Novokuznetsk" | "Asia/Novosibirsk" | "Asia/Omsk" | "Asia/Oral" | "Asia/Phnom_Penh" | "Asia/Pontianak" | "Asia/Pyongyang" | "Asia/Qatar" | "Asia/Qostanay" | "Asia/Qyzylorda" | "Asia/Rangoon" | "Asia/Riyadh" | "Asia/Saigon" | "Asia/Sakhalin" | "Asia/Samarkand" | "Asia/Seoul" | "Asia/Shanghai" | "Asia/Singapore" | "Asia/Srednekolymsk" | "Asia/Taipei" | "Asia/Tashkent" | "Asia/Tbilisi" | "Asia/Tehran" | "Asia/Tel_Aviv" | "Asia/Thimbu" | "Asia/Thimphu" | "Asia/Tokyo" | "Asia/Tomsk" | "Asia/Ujung_Pandang" | "Asia/Ulaanbaatar" | "Asia/Ulan_Bator" | "Asia/Urumqi" | "Asia/Ust-Nera" | "Asia/Vientiane" | "Asia/Vladivostok" | "Asia/Yakutsk" | "Asia/Yangon" | "Asia/Yekaterinburg" | "Asia/Yerevan" | "Atlantic/Azores" | "Atlantic/Bermuda" | "Atlantic/Canary" | "Atlantic/Cape_Verde" | "Atlantic/Faeroe" | "Atlantic/Faroe" | "Atlantic/Jan_Mayen" | "Atlantic/Madeira" | "Atlantic/Reykjavik" | "Atlantic/South_Georgia" | "Atlantic/St_Helena" | "Atlantic/Stanley" | "Australia/ACT" | "Australia/Adelaide" | "Australia/Brisbane" | "Australia/Broken_Hill" | "Australia/Canberra" | "Australia/Currie" | "Australia/Darwin" | "Australia/Eucla" | "Australia/Hobart" | "Australia/LHI" | "Australia/Lindeman" | "Australia/Lord_Howe" | "Australia/Melbourne" | "Australia/NSW" | "Australia/North" | "Australia/Perth" | "Australia/Queensland" | "Australia/South" | "Australia/Sydney" | "Australia/Tasmania" | "Australia/Victoria" | "Australia/West" | "Australia/Yancowinna" | "Brazil/Acre" | "Brazil/DeNoronha" | "Brazil/East" | "Brazil/West" | "CET" | "CST6CDT" | "Canada/Atlantic" | "Canada/Central" | "Canada/Eastern" | "Canada/Mountain" | "Canada/Newfoundland" | "Canada/Pacific" | "Canada/Saskatchewan" | "Canada/Yukon" | "Chile/Continental" | "Chile/EasterIsland" | "Cuba" | "EET" | "EST" | "EST5EDT" | "Egypt" | "Eire" | "Etc/GMT" | "Etc/GMT+0" | "Etc/GMT+1" | "Etc/GMT+10" | "Etc/GMT+11" | "Etc/GMT+12" | "Etc/GMT+2" | "Etc/GMT+3" | "Etc/GMT+4" | "Etc/GMT+5" | "Etc/GMT+6" | "Etc/GMT+7" | "Etc/GMT+8" | "Etc/GMT+9" | "Etc/GMT-0" | "Etc/GMT-1" | "Etc/GMT-10" | "Etc/GMT-11" | "Etc/GMT-12" | "Etc/GMT-13" | "Etc/GMT-14" | "Etc/GMT-2" | "Etc/GMT-3" | "Etc/GMT-4" | "Etc/GMT-5" | "Etc/GMT-6" | "Etc/GMT-7" | "Etc/GMT-8" | "Etc/GMT-9" | "Etc/GMT0" | "Etc/Greenwich" | "Etc/UCT" | "Etc/UTC" | "Etc/Universal" | "Etc/Zulu" | "Europe/Amsterdam" | "Europe/Andorra" | "Europe/Astrakhan" | "Europe/Athens" | "Europe/Belfast" | "Europe/Belgrade" | "Europe/Berlin" | "Europe/Bratislava" | "Europe/Brussels" | "Europe/Bucharest" | "Europe/Budapest" | "Europe/Busingen" | "Europe/Chisinau" | "Europe/Copenhagen" | "Europe/Dublin" | "Europe/Gibraltar" | "Europe/Guernsey" | "Europe/Helsinki" | "Europe/Isle_of_Man" | "Europe/Istanbul" | "Europe/Jersey" | "Europe/Kaliningrad" | "Europe/Kiev" | "Europe/Kirov" | "Europe/Kyiv" | "Europe/Lisbon" | "Europe/Ljubljana" | "Europe/London" | "Europe/Luxembourg" | "Europe/Madrid" | "Europe/Malta" | "Europe/Mariehamn" | "Europe/Minsk" | "Europe/Monaco" | "Europe/Moscow" | "Europe/Nicosia" | "Europe/Oslo" | "Europe/Paris" | "Europe/Podgorica" | "Europe/Prague" | "Europe/Riga" | "Europe/Rome" | "Europe/Samara" | "Europe/San_Marino" | "Europe/Sarajevo" | "Europe/Saratov" | "Europe/Simferopol" | "Europe/Skopje" | "Europe/Sofia" | "Europe/Stockholm" | "Europe/Tallinn" | "Europe/Tirane" | "Europe/Tiraspol" | "Europe/Ulyanovsk" | "Europe/Uzhgorod" | "Europe/Vaduz" | "Europe/Vatican" | "Europe/Vienna" | "Europe/Vilnius" | "Europe/Volgograd" | "Europe/Warsaw" | "Europe/Zagreb" | "Europe/Zaporozhye" | "Europe/Zurich" | "Factory" | "GB" | "GB-Eire" | "GMT" | "GMT+0" | "GMT-0" | "GMT0" | "Greenwich" | "HST" | "Hongkong" | "Iceland" | "Indian/Antananarivo" | "Indian/Chagos" | "Indian/Christmas" | "Indian/Cocos" | "Indian/Comoro" | "Indian/Kerguelen" | "Indian/Mahe" | "Indian/Maldives" | "Indian/Mauritius" | "Indian/Mayotte" | "Indian/Reunion" | "Iran" | "Israel" | "Jamaica" | "Japan" | "Kwajalein" | "Libya" | "MET" | "MST" | "MST7MDT" | "Mexico/BajaNorte" | "Mexico/BajaSur" | "Mexico/General" | "NZ" | "NZ-CHAT" | "Navajo" | "PRC" | "PST8PDT" | "Pacific/Apia" | "Pacific/Auckland" | "Pacific/Bougainville" | "Pacific/Chatham" | "Pacific/Chuuk" | "Pacific/Easter" | "Pacific/Efate" | "Pacific/Enderbury" | "Pacific/Fakaofo" | "Pacific/Fiji" | "Pacific/Funafuti" | "Pacific/Galapagos" | "Pacific/Gambier" | "Pacific/Guadalcanal" | "Pacific/Guam" | "Pacific/Honolulu" | "Pacific/Johnston" | "Pacific/Kanton" | "Pacific/Kiritimati" | "Pacific/Kosrae" | "Pacific/Kwajalein" | "Pacific/Majuro" | "Pacific/Marquesas" | "Pacific/Midway" | "Pacific/Nauru" | "Pacific/Niue" | "Pacific/Norfolk" | "Pacific/Noumea" | "Pacific/Pago_Pago" | "Pacific/Palau" | "Pacific/Pitcairn" | "Pacific/Pohnpei" | "Pacific/Ponape" | "Pacific/Port_Moresby" | "Pacific/Rarotonga" | "Pacific/Saipan" | "Pacific/Samoa" | "Pacific/Tahiti" | "Pacific/Tarawa" | "Pacific/Tongatapu" | "Pacific/Truk" | "Pacific/Wake" | "Pacific/Wallis" | "Pacific/Yap" | "Poland" | "Portugal" | "ROC" | "ROK" | "Singapore" | "Turkey" | "UCT" | "US/Alaska" | "US/Aleutian" | "US/Arizona" | "US/Central" | "US/East-Indiana" | "US/Eastern" | "US/Hawaii" | "US/Indiana-Starke" | "US/Michigan" | "US/Mountain" | "US/Pacific" | "US/Samoa" | "UTC" | "Universal" | "W-SU" | "WET" | "Zulu";
            /** Format: int64 */
            total_groups: bigint;
            until_date: string | null;
        };
        DeadlinePreview: {
            /** Format: date-time */
            as_of: string;
            category: components["schemas"]["CategorySummary"];
            min_remaining: string | null;
            /** Format: int64 */
            page: bigint;
            /** Format: int64 */
            page_size: bigint;
            results: {
                adjusted_due_at: string | null;
                due_at: string | null;
                /** Format: int64 */
                id: bigint;
                remaining: string | null;
                subject: string;
            }[];
            shift: string;
            /** Format: int64 */
            total_tickets: bigint;
        };
        GoDjAPIError: {
            code: string;
            errors: {
                code: string;
                field: string;
                params: {
                    key: string;
                    value: string;
                }[];
            }[];
        };
        Label: {
            /** Format: int64 */
            readonly category: bigint;
            /** Format: int64 */
            readonly id: bigint;
            name: string;
        };
        LabelCreate: {
            name: string;
        };
        LabelEnsureResult: {
            created: boolean;
            label: components["schemas"]["Label"];
        };
        LabelList: {
            /** Format: int64 */
            count: bigint;
            items: components["schemas"]["Label"][];
            /** Format: int64 */
            limit: bigint;
            /** Format: int64 */
            offset: bigint;
        };
        LabelPatch: {
            name?: string;
        };
        LabelUpdate: {
            name: string;
        };
        LabelUsage: {
            category: components["schemas"]["CategorySummary"];
            delta: string;
            elapsed_divisor: string;
            elapsed_factor: string;
            factor: string;
            /** Format: int64 */
            next_page?: bigint;
            /** Format: int64 */
            page: bigint;
            /** Format: int64 */
            page_size: bigint;
            /** Format: int64 */
            previous_page?: bigint;
            results: {
                adjusted_cost_total: string | null;
                adjusted_elapsed_total: string | null;
                /** Format: int64 */
                closed: bigint;
                effort_average: number | null;
                elapsed_total: string | null;
                expected_cost_total: string | null;
                /** Format: int64 */
                id: bigint;
                name: string;
                /** Format: int64 */
                open: bigint;
                /** Format: int64 */
                total: bigint;
            }[];
            /** Format: int64 */
            total_labels: bigint;
            usage: string;
        };
        ServicePreview: {
            category: components["schemas"]["CategorySummary"];
            min_start: string | null;
            /** Format: int64 */
            page: bigint;
            /** Format: int64 */
            page_size: bigint;
            results: {
                adjusted_start: string | null;
                deadline_slack: string | null;
                due_at: string | null;
                elapsed: string | null;
                finish_at: string | null;
                /** Format: int64 */
                id: bigint;
                service_at: string | null;
                service_on: string | null;
                service_start: string | null;
                subject: string;
            }[];
            shift: string;
            /** Format: int64 */
            total_tickets: bigint;
        };
        Ticket: {
            /** Format: int64 */
            readonly category: bigint;
            closed: boolean;
            details: string | null;
            due_at: string | null;
            effort: number | null;
            elapsed: string | null;
            expected_cost: string | null;
            external_payload: JSONDocument | null;
            readonly external_payload_digest: string | null;
            external_reference: string | null;
            external_url: string | null;
            /** Format: int64 */
            readonly id: bigint;
            readonly labels: bigint[];
            priority: bigint | null;
            resolution: string | null;
            reviewed: boolean | null;
            service_at: string | null;
            service_on: string | null;
            subject: string;
        };
        TicketBulkPatch: {
            closed?: boolean;
            details?: string | null;
            due_at?: string | null;
            effort?: number | null;
            elapsed?: string | null;
            expected_cost?: string | null;
            external_payload?: JSONDocument | null;
            external_reference?: string | null;
            external_url?: string | null;
            /** Format: int64 */
            id: bigint;
            labels?: bigint[];
            priority?: (1n | 0n | -1n) | null;
            resolution?: string | null;
            reviewed?: boolean | null;
            service_at?: string | null;
            service_on?: string | null;
            subject?: string;
        };
        TicketCreate: {
            /** @default false */
            closed?: boolean;
            details?: string | null;
            due_at?: string | null;
            effort?: number | null;
            elapsed?: string | null;
            expected_cost?: string | null;
            external_payload?: JSONDocument | null;
            external_reference?: string | null;
            external_url?: string | null;
            labels?: bigint[];
            priority?: (1n | 0n | -1n) | null;
            resolution?: string | null;
            reviewed?: boolean | null;
            service_at?: string | null;
            service_on?: string | null;
            subject: string;
        };
        TicketDetail: {
            category: components["schemas"]["CategorySummary"];
            ticket: components["schemas"]["Ticket"];
        };
        TicketPatch: {
            closed?: boolean;
            details?: string | null;
            due_at?: string | null;
            effort?: number | null;
            elapsed?: string | null;
            expected_cost?: string | null;
            external_payload?: JSONDocument | null;
            external_reference?: string | null;
            external_url?: string | null;
            labels?: bigint[];
            priority?: (1n | 0n | -1n) | null;
            resolution?: string | null;
            reviewed?: boolean | null;
            service_at?: string | null;
            service_on?: string | null;
            subject?: string;
        };
        TicketPriorityRaise: {
            ids: bigint[];
        };
        TicketSummary: {
            category: components["schemas"]["CategorySummary"];
            /** Format: int64 */
            min_open: bigint;
            /** Format: int64 */
            min_open_basis_points: bigint;
            /** Format: int64 */
            page: bigint;
            /** Format: int64 */
            page_size: bigint;
            results: {
                /** Format: int64 */
                closed: bigint;
                effort_average: number | null;
                elapsed_total: string | null;
                expected_cost_total: string | null;
                /** Format: int64 */
                open: bigint;
                /** Format: int64 */
                open_basis_points: bigint;
                priority: bigint | null;
                priority_label: string;
                raise_to_label: string;
                /** Format: int64 */
                raise_to_priority: bigint;
                /** Format: int64 */
                total: bigint;
                would_change: boolean;
            }[];
            /** Format: int64 */
            total_groups: bigint;
        };
        TicketUpdate: {
            /** @default false */
            closed?: boolean;
            details?: string | null;
            due_at?: string | null;
            effort?: number | null;
            elapsed?: string | null;
            expected_cost?: string | null;
            external_payload?: JSONDocument | null;
            external_reference?: string | null;
            external_url?: string | null;
            labels?: bigint[];
            priority?: (1n | 0n | -1n) | null;
            resolution?: string | null;
            reviewed?: boolean | null;
            service_at?: string | null;
            service_on?: string | null;
            subject: string;
        };
    };
    responses: never;
    parameters: never;
    requestBodies: never;
    headers: never;
    pathItems: never;
}
export type $defs = Record<string, never>;
export interface operations {
    "helpdesk:label-list": {
        parameters: {
            query?: {
                /** @description Maximum page size; unsigned decimal digits, including leading zeroes. */
                limit?: bigint;
                /** @description Rows to skip; unsigned decimal digits, including leading zeroes. */
                offset?: bigint;
                /** @description Literal name substring; empty means no filter. */
                search?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The scoped page. */
            200: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["LabelList"];
                };
            };
            /** @description Invalid list search, pagination or query parameters. */
            400: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The current account no longer permits this operation. */
            403: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:label-create": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description One JSON object; unknown/duplicate members, null name and trailing data are rejected. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["LabelCreate"];
            };
        };
        responses: {
            /** @description The saved label. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Label"];
                };
            };
            /** @description Invalid input or duplicate name in this category. Preflight duplicates use __all__/unique_together; a concurrent native conflict uses __all__/unique. */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The current account no longer permits this operation. */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The label or assigned category does not exist in the selected scope. */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The JSON body exceeds 4096 bytes. */
            413: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The body is not application/json. */
            415: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:label-detail": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description A canonical non-negative int64 decimal path segment. Invalid spellings are not routed. */
                id: bigint;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The label. */
            200: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Label"];
                };
            };
            /** @description The current account no longer permits this operation. */
            403: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The label or assigned category does not exist in the selected scope. */
            404: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:label-update": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description A canonical non-negative int64 decimal path segment. Invalid spellings are not routed. */
                id: bigint;
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["LabelUpdate"];
            };
        };
        responses: {
            /** @description The saved label. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Label"];
                };
            };
            /** @description Invalid input or duplicate name in this category. Preflight duplicates use __all__/unique_together; a concurrent native conflict uses __all__/unique. */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The current account no longer permits this operation. */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The label or assigned category does not exist in the selected scope. */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The JSON body exceeds 4096 bytes. */
            413: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The body is not application/json. */
            415: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:label-delete": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description A canonical non-negative int64 decimal path segment. Invalid spellings are not routed. */
                id: bigint;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The label and its ticket links were deleted. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description The deletion was rejected by application validation. */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The current account no longer permits this operation. */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The label or assigned category does not exist in the selected scope. */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:label-patch": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description A canonical non-negative int64 decimal path segment. Invalid spellings are not routed. */
                id: bigint;
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["LabelPatch"];
            };
        };
        responses: {
            /** @description The saved label. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Label"];
                };
            };
            /** @description Invalid input or duplicate name in this category. Preflight duplicates use __all__/unique_together; a concurrent native conflict uses __all__/unique. */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The current account no longer permits this operation. */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The label or assigned category does not exist in the selected scope. */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The JSON body exceeds 4096 bytes. */
            413: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The body is not application/json. */
            415: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:label-ensure": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description One JSON object; unknown/duplicate members, null name and trailing data are rejected. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["LabelCreate"];
            };
        };
        responses: {
            /** @description The existing scoped label; created is false. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["LabelEnsureResult"];
                };
            };
            /** @description The newly committed scoped label; created is true. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["LabelEnsureResult"];
                };
            };
            /** @description Invalid name, body or query parameters. A native unique conflict with no matching visible label uses __all__/unique after confirmed rollback. */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The current account no longer permits this operation. */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The label or assigned category does not exist in the selected scope. */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The JSON body exceeds 4096 bytes. */
            413: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The body is not application/json. */
            415: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:label-usage": {
        parameters: {
            query?: {
                /** @description Exact adjustment applied to each present ticket cost before summing; up to 12 whole digits and 2 decimal places. Defaults to 0. */
                delta?: string;
                /** @description Exact positive elapsed-time divisor, up to 2 whole digits and 4 decimal places; defaults to 1. Zero and negative values are rejected. */
                elapsed_divisor?: string;
                /** @description Exact elapsed-time multiplier, up to 2 whole digits and 4 decimal places; defaults to 1. Each present elapsed time is multiplied then divided before summing; only the final total is rounded to the nearest microsecond, with ties to even. */
                elapsed_factor?: string;
                /** @description Exact multiplier applied to each present ticket cost before summing; up to 2 whole digits and 4 decimal places. Defaults to 1. */
                factor?: string;
                /** @description Page number; canonical positive decimal integer. */
                p?: bigint;
                /** @description Include all labels, labels with at least one in-category ticket, or labels without in-category tickets. */
                usage?: "all" | "used" | "unused";
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The current category and filtered label usage page. */
            200: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["LabelUsage"];
                };
            };
            /** @description Invalid label usage query parameters. */
            400: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The current account no longer permits this operation. */
            403: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The application's category no longer exists. */
            404: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:ticket-list": {
        parameters: {
            query?: {
                /** @description Literal case-insensitive subject or whole external JSON substring, at most 64 UTF-8 bytes. Empty means no filter. JSON containment is a separate operation. */
                search?: string;
                /** @description Literal case-insensitive text substring at external_payload.source, at most 64 UTF-8 bytes. Empty means no filter. A missing source does not match a nonempty filter. */
                source?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The selected category's tickets. */
            200: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Ticket"][];
                };
            };
            /** @description The query parameters are invalid. */
            400: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:ticket-create": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description The body must be one JSON object, limited to 4096 bytes and depth 16. The JSON string limit is 65536 bytes, subject to the smaller whole-body limit. Duplicate members and trailing data are rejected. Subject is required. Omitted closed defaults to false; omitted details, priority, resolution, due_at, reviewed, service_on, service_at, elapsed, effort, expected_cost, external_reference and external_payload become null. External_payload accepts any JSON value with exact number tokens and canonical object order. JSON null clears the SQL value; PUT/PATCH omission preserves it. Empty objects, arrays and strings are present values. Empty object keys are accepted inside external_payload. Duplicate keys, NUL, malformed Unicode and request or model budget overflows are rejected. JSON strings remain strings rather than being parsed a second time. The payload itself is limited to depth 14 so it also fits the detail/list response envelope. Native storage normalization is checked inside the transaction before a write is committed. External_reference uses a canonical lowercase hyphenated UUID string for clients and responses. Runtime input also accepts UUID aliases, exact unsigned 128-bit JSON integer tokens, and booleans as zero or one; floating tokens such as 1.0 are invalid. The all-zero UUID is a present value and is unique across all tickets, as is every non-null external reference. Multiple SQL null references are allowed. Duplicate input returns 400 validation_error with the external_reference field and unique code. A concurrent storage conflict returns the same code on __all__ without disclosing a stored value. The transaction rolls back on either rejection. Null clears the reference, while PUT/PATCH omission preserves it. Expected_cost is an exact decimal with up to 14 total digits and 2 decimal places, returned as a fixed-scale JSON string. Decimal strings and exact JSON number tokens are accepted; excess precision/scale and non-finite values are rejected before persistence. Null clears the cost, while PUT/PATCH omission preserves an existing value. Boolean, array and object values are invalid. Effort is a finite binary64 work quantity; JSON numbers, booleans and decimal strings follow field conversion, rounding to binary64. Non-finite inputs and overflowing JSON integers are rejected before persistence. Elapsed is a signed duration with microsecond precision, rendered as normalized [days ]HH:MM:SS[.ffffff]. Duration strings accept Django day/time and ISO week/day/time inputs; numbers follow the pinned DRF JSON-number profile. Service_at is a clock without a date or timezone, with microsecond precision; accepted ISO offsets are discarded without converting the clock. Service_on is a calendar date without a clock or timezone; ISO calendar, compact and week inputs normalize to YYYY-MM-DD in years 0001 through 9999. Reviewed accepts only JSON true, false, or null; false is distinct from null. Due_at requires an RFC 3339 timestamp with an explicit offset; instants are normalized to UTC microseconds, truncating finer precision. Empty details and resolution are distinct from null. Resolution is multiline text without a model length limit; the request body budget still applies. Priority accepts 1 (Urgent), 0 (Normal), -1 (Low), or null; zero is distinct from null. Existing stored priorities outside these input choices remain visible in responses. Subject, details and resolution text is trimmed. The generated id and assigned category cannot be supplied. Labels is an optional non-null integer array; omission creates an empty collection, duplicates are collapsed, and only positive label IDs in the selected category are accepted. AddTicket and ViewLabel are checked before parsing; the whole candidate set and admitted permissions are rechecked in the same transaction as the scalar write. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["TicketCreate"];
            };
        };
        responses: {
            /** @description The created ticket. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Ticket"];
                };
            };
            /** @description The body cannot be parsed, a supplied field is invalid, or a non-null external reference is already in use. A concurrent uniqueness conflict uses the __all__ diagnostic field. */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The current account no longer permits this operation. */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The application's selected category no longer exists. */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The request body exceeds 4096 bytes. */
            413: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The request Content-Type is not supported application/json. */
            415: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:ticket-detail": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description A canonical non-negative int64 decimal path segment. Invalid spellings are not routed. */
                id: bigint;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The ticket and its category summary. */
            200: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TicketDetail"];
                };
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The ticket does not exist in the selected category or its identifier is not positive. */
            404: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:ticket-update": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description A canonical non-negative int64 decimal path segment. Invalid spellings are not routed. */
                id: bigint;
            };
            cookie?: never;
        };
        /** @description Uses the create input's parsing and normalization limits. Subject is required; omitted closed defaults to false. Omitted nullable fields are preserved. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["TicketUpdate"];
            };
        };
        responses: {
            /** @description The updated ticket. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Ticket"];
                };
            };
            /** @description The body cannot be parsed, a supplied field is invalid, or a non-null external reference is already in use. A concurrent uniqueness conflict uses the __all__ diagnostic field. */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The ticket does not exist in the selected category or its identifier is not positive. */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The request body exceeds 4096 bytes. */
            413: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The request Content-Type is not supported application/json. */
            415: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:ticket-delete": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description A canonical non-negative int64 decimal path segment. Invalid spellings are not routed. */
                id: bigint;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The ticket and its label links were deleted. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /** @description A related object protects the ticket. */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The ticket does not exist in the selected category or its identifier is not positive. */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:ticket-patch": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description A canonical non-negative int64 decimal path segment. Invalid spellings are not routed. */
                id: bigint;
            };
            cookie?: never;
        };
        /** @description Uses the create input's parsing and normalization limits. Every field is optional and defaults are not applied. Omitted fields, including closed, are preserved. An empty object returns the existing ticket without an UPDATE. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["TicketPatch"];
            };
        };
        responses: {
            /** @description The updated ticket. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Ticket"];
                };
            };
            /** @description The body cannot be parsed, a supplied field is invalid, or a non-null external reference is already in use. A concurrent uniqueness conflict uses the __all__ diagnostic field. */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The ticket does not exist in the selected category or its identifier is not positive. */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The request body exceeds 4096 bytes. */
            413: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The request Content-Type is not supported application/json. */
            415: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:ticket-bulk-create": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description A nonempty array of at most 40 TicketCreate objects; the whole body is limited to 163840 bytes, depth 16 and 65536 values. Every item's compact JSON is limited to 4096 bytes and the ordinary TicketCreate field policy. The single-request limits on duplicate keys, exact numbers, Unicode, NUL, read-only/unknown fields and external JSON still apply. Blank arrays and non-object items are rejected. Omitted fields use the same defaults and SQL nulls as single creation. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["TicketCreate"][];
            };
        };
        responses: {
            /** @description All created tickets in input order; shared 1 MiB, depth 16 and 65536-value response budget. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Ticket"][];
                };
            };
            /** @description Malformed input, invalid count, indexed validation or uniqueness rejection; nothing is created. */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The current account no longer permits this operation. */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The selected category no longer exists. */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The whole request exceeds its byte limit. */
            413: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Exactly one supported application/json Content-Type is required. */
            415: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:ticket-bulk-update": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description A nonempty array of at most 40 TicketBulkPatch objects. Each object requires one exact positive int64 id and any TicketPatch fields. Duplicate IDs are rejected. The complete body is bounded to 163840 bytes, depth 16 and 65536 values; each compact object is bounded to 4096 bytes. TicketPatch's exact-number, Unicode, duplicate-key, external JSON and field validation rules apply. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["TicketBulkPatch"][];
            };
        };
        responses: {
            /** @description All selected tickets in input order; one shared 1 MiB, depth 16 and 65536-value response budget. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Ticket"][];
                };
            };
            /** @description Malformed input, duplicate or invalid IDs, indexed validation or uniqueness rejection; nothing is changed. */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description At least one selected ticket is absent from the current category. */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The whole request exceeds its byte limit. */
            413: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Exactly one supported application/json Content-Type is required. */
            415: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:deadline-calendar": {
        parameters: {
            query: {
                /** @description Explicit reference instant for counting overdue open tickets; normalized to UTC microseconds. */
                as_of: string;
                /** @description Optional inclusive first period start date, exactly YYYY-MM-DD. Excludes unset deadlines. */
                from_date?: string;
                /** @description Page number; canonical positive decimal integer. */
                p?: bigint;
                /** @description Calendar period: day, week, month, quarter or year; defaults to day. Weeks begin on Monday; periods use time_zone. */
                period?: "day" | "week" | "month" | "quarter" | "year";
                /** @description Exact IANA name or alias from the declared pinned database; defaults to UTC. Sets the calendar dates used for grouping and period-start bounds. Reference and deadline instants remain UTC. */
                time_zone?: "Africa/Abidjan" | "Africa/Accra" | "Africa/Addis_Ababa" | "Africa/Algiers" | "Africa/Asmara" | "Africa/Asmera" | "Africa/Bamako" | "Africa/Bangui" | "Africa/Banjul" | "Africa/Bissau" | "Africa/Blantyre" | "Africa/Brazzaville" | "Africa/Bujumbura" | "Africa/Cairo" | "Africa/Casablanca" | "Africa/Ceuta" | "Africa/Conakry" | "Africa/Dakar" | "Africa/Dar_es_Salaam" | "Africa/Djibouti" | "Africa/Douala" | "Africa/El_Aaiun" | "Africa/Freetown" | "Africa/Gaborone" | "Africa/Harare" | "Africa/Johannesburg" | "Africa/Juba" | "Africa/Kampala" | "Africa/Khartoum" | "Africa/Kigali" | "Africa/Kinshasa" | "Africa/Lagos" | "Africa/Libreville" | "Africa/Lome" | "Africa/Luanda" | "Africa/Lubumbashi" | "Africa/Lusaka" | "Africa/Malabo" | "Africa/Maputo" | "Africa/Maseru" | "Africa/Mbabane" | "Africa/Mogadishu" | "Africa/Monrovia" | "Africa/Nairobi" | "Africa/Ndjamena" | "Africa/Niamey" | "Africa/Nouakchott" | "Africa/Ouagadougou" | "Africa/Porto-Novo" | "Africa/Sao_Tome" | "Africa/Timbuktu" | "Africa/Tripoli" | "Africa/Tunis" | "Africa/Windhoek" | "America/Adak" | "America/Anchorage" | "America/Anguilla" | "America/Antigua" | "America/Araguaina" | "America/Argentina/Buenos_Aires" | "America/Argentina/Catamarca" | "America/Argentina/ComodRivadavia" | "America/Argentina/Cordoba" | "America/Argentina/Jujuy" | "America/Argentina/La_Rioja" | "America/Argentina/Mendoza" | "America/Argentina/Rio_Gallegos" | "America/Argentina/Salta" | "America/Argentina/San_Juan" | "America/Argentina/San_Luis" | "America/Argentina/Tucuman" | "America/Argentina/Ushuaia" | "America/Aruba" | "America/Asuncion" | "America/Atikokan" | "America/Atka" | "America/Bahia" | "America/Bahia_Banderas" | "America/Barbados" | "America/Belem" | "America/Belize" | "America/Blanc-Sablon" | "America/Boa_Vista" | "America/Bogota" | "America/Boise" | "America/Buenos_Aires" | "America/Cambridge_Bay" | "America/Campo_Grande" | "America/Cancun" | "America/Caracas" | "America/Catamarca" | "America/Cayenne" | "America/Cayman" | "America/Chicago" | "America/Chihuahua" | "America/Ciudad_Juarez" | "America/Coral_Harbour" | "America/Cordoba" | "America/Costa_Rica" | "America/Coyhaique" | "America/Creston" | "America/Cuiaba" | "America/Curacao" | "America/Danmarkshavn" | "America/Dawson" | "America/Dawson_Creek" | "America/Denver" | "America/Detroit" | "America/Dominica" | "America/Edmonton" | "America/Eirunepe" | "America/El_Salvador" | "America/Ensenada" | "America/Fort_Nelson" | "America/Fort_Wayne" | "America/Fortaleza" | "America/Glace_Bay" | "America/Godthab" | "America/Goose_Bay" | "America/Grand_Turk" | "America/Grenada" | "America/Guadeloupe" | "America/Guatemala" | "America/Guayaquil" | "America/Guyana" | "America/Halifax" | "America/Havana" | "America/Hermosillo" | "America/Indiana/Indianapolis" | "America/Indiana/Knox" | "America/Indiana/Marengo" | "America/Indiana/Petersburg" | "America/Indiana/Tell_City" | "America/Indiana/Vevay" | "America/Indiana/Vincennes" | "America/Indiana/Winamac" | "America/Indianapolis" | "America/Inuvik" | "America/Iqaluit" | "America/Jamaica" | "America/Jujuy" | "America/Juneau" | "America/Kentucky/Louisville" | "America/Kentucky/Monticello" | "America/Knox_IN" | "America/Kralendijk" | "America/La_Paz" | "America/Lima" | "America/Los_Angeles" | "America/Louisville" | "America/Lower_Princes" | "America/Maceio" | "America/Managua" | "America/Manaus" | "America/Marigot" | "America/Martinique" | "America/Matamoros" | "America/Mazatlan" | "America/Mendoza" | "America/Menominee" | "America/Merida" | "America/Metlakatla" | "America/Mexico_City" | "America/Miquelon" | "America/Moncton" | "America/Monterrey" | "America/Montevideo" | "America/Montreal" | "America/Montserrat" | "America/Nassau" | "America/New_York" | "America/Nipigon" | "America/Nome" | "America/Noronha" | "America/North_Dakota/Beulah" | "America/North_Dakota/Center" | "America/North_Dakota/New_Salem" | "America/Nuuk" | "America/Ojinaga" | "America/Panama" | "America/Pangnirtung" | "America/Paramaribo" | "America/Phoenix" | "America/Port-au-Prince" | "America/Port_of_Spain" | "America/Porto_Acre" | "America/Porto_Velho" | "America/Puerto_Rico" | "America/Punta_Arenas" | "America/Rainy_River" | "America/Rankin_Inlet" | "America/Recife" | "America/Regina" | "America/Resolute" | "America/Rio_Branco" | "America/Rosario" | "America/Santa_Isabel" | "America/Santarem" | "America/Santiago" | "America/Santo_Domingo" | "America/Sao_Paulo" | "America/Scoresbysund" | "America/Shiprock" | "America/Sitka" | "America/St_Barthelemy" | "America/St_Johns" | "America/St_Kitts" | "America/St_Lucia" | "America/St_Thomas" | "America/St_Vincent" | "America/Swift_Current" | "America/Tegucigalpa" | "America/Thule" | "America/Thunder_Bay" | "America/Tijuana" | "America/Toronto" | "America/Tortola" | "America/Vancouver" | "America/Virgin" | "America/Whitehorse" | "America/Winnipeg" | "America/Yakutat" | "America/Yellowknife" | "Antarctica/Casey" | "Antarctica/Davis" | "Antarctica/DumontDUrville" | "Antarctica/Macquarie" | "Antarctica/Mawson" | "Antarctica/McMurdo" | "Antarctica/Palmer" | "Antarctica/Rothera" | "Antarctica/South_Pole" | "Antarctica/Syowa" | "Antarctica/Troll" | "Antarctica/Vostok" | "Arctic/Longyearbyen" | "Asia/Aden" | "Asia/Almaty" | "Asia/Amman" | "Asia/Anadyr" | "Asia/Aqtau" | "Asia/Aqtobe" | "Asia/Ashgabat" | "Asia/Ashkhabad" | "Asia/Atyrau" | "Asia/Baghdad" | "Asia/Bahrain" | "Asia/Baku" | "Asia/Bangkok" | "Asia/Barnaul" | "Asia/Beirut" | "Asia/Bishkek" | "Asia/Brunei" | "Asia/Calcutta" | "Asia/Chita" | "Asia/Choibalsan" | "Asia/Chongqing" | "Asia/Chungking" | "Asia/Colombo" | "Asia/Dacca" | "Asia/Damascus" | "Asia/Dhaka" | "Asia/Dili" | "Asia/Dubai" | "Asia/Dushanbe" | "Asia/Famagusta" | "Asia/Gaza" | "Asia/Harbin" | "Asia/Hebron" | "Asia/Ho_Chi_Minh" | "Asia/Hong_Kong" | "Asia/Hovd" | "Asia/Irkutsk" | "Asia/Istanbul" | "Asia/Jakarta" | "Asia/Jayapura" | "Asia/Jerusalem" | "Asia/Kabul" | "Asia/Kamchatka" | "Asia/Karachi" | "Asia/Kashgar" | "Asia/Kathmandu" | "Asia/Katmandu" | "Asia/Khandyga" | "Asia/Kolkata" | "Asia/Krasnoyarsk" | "Asia/Kuala_Lumpur" | "Asia/Kuching" | "Asia/Kuwait" | "Asia/Macao" | "Asia/Macau" | "Asia/Magadan" | "Asia/Makassar" | "Asia/Manila" | "Asia/Muscat" | "Asia/Nicosia" | "Asia/Novokuznetsk" | "Asia/Novosibirsk" | "Asia/Omsk" | "Asia/Oral" | "Asia/Phnom_Penh" | "Asia/Pontianak" | "Asia/Pyongyang" | "Asia/Qatar" | "Asia/Qostanay" | "Asia/Qyzylorda" | "Asia/Rangoon" | "Asia/Riyadh" | "Asia/Saigon" | "Asia/Sakhalin" | "Asia/Samarkand" | "Asia/Seoul" | "Asia/Shanghai" | "Asia/Singapore" | "Asia/Srednekolymsk" | "Asia/Taipei" | "Asia/Tashkent" | "Asia/Tbilisi" | "Asia/Tehran" | "Asia/Tel_Aviv" | "Asia/Thimbu" | "Asia/Thimphu" | "Asia/Tokyo" | "Asia/Tomsk" | "Asia/Ujung_Pandang" | "Asia/Ulaanbaatar" | "Asia/Ulan_Bator" | "Asia/Urumqi" | "Asia/Ust-Nera" | "Asia/Vientiane" | "Asia/Vladivostok" | "Asia/Yakutsk" | "Asia/Yangon" | "Asia/Yekaterinburg" | "Asia/Yerevan" | "Atlantic/Azores" | "Atlantic/Bermuda" | "Atlantic/Canary" | "Atlantic/Cape_Verde" | "Atlantic/Faeroe" | "Atlantic/Faroe" | "Atlantic/Jan_Mayen" | "Atlantic/Madeira" | "Atlantic/Reykjavik" | "Atlantic/South_Georgia" | "Atlantic/St_Helena" | "Atlantic/Stanley" | "Australia/ACT" | "Australia/Adelaide" | "Australia/Brisbane" | "Australia/Broken_Hill" | "Australia/Canberra" | "Australia/Currie" | "Australia/Darwin" | "Australia/Eucla" | "Australia/Hobart" | "Australia/LHI" | "Australia/Lindeman" | "Australia/Lord_Howe" | "Australia/Melbourne" | "Australia/NSW" | "Australia/North" | "Australia/Perth" | "Australia/Queensland" | "Australia/South" | "Australia/Sydney" | "Australia/Tasmania" | "Australia/Victoria" | "Australia/West" | "Australia/Yancowinna" | "Brazil/Acre" | "Brazil/DeNoronha" | "Brazil/East" | "Brazil/West" | "CET" | "CST6CDT" | "Canada/Atlantic" | "Canada/Central" | "Canada/Eastern" | "Canada/Mountain" | "Canada/Newfoundland" | "Canada/Pacific" | "Canada/Saskatchewan" | "Canada/Yukon" | "Chile/Continental" | "Chile/EasterIsland" | "Cuba" | "EET" | "EST" | "EST5EDT" | "Egypt" | "Eire" | "Etc/GMT" | "Etc/GMT+0" | "Etc/GMT+1" | "Etc/GMT+10" | "Etc/GMT+11" | "Etc/GMT+12" | "Etc/GMT+2" | "Etc/GMT+3" | "Etc/GMT+4" | "Etc/GMT+5" | "Etc/GMT+6" | "Etc/GMT+7" | "Etc/GMT+8" | "Etc/GMT+9" | "Etc/GMT-0" | "Etc/GMT-1" | "Etc/GMT-10" | "Etc/GMT-11" | "Etc/GMT-12" | "Etc/GMT-13" | "Etc/GMT-14" | "Etc/GMT-2" | "Etc/GMT-3" | "Etc/GMT-4" | "Etc/GMT-5" | "Etc/GMT-6" | "Etc/GMT-7" | "Etc/GMT-8" | "Etc/GMT-9" | "Etc/GMT0" | "Etc/Greenwich" | "Etc/UCT" | "Etc/UTC" | "Etc/Universal" | "Etc/Zulu" | "Europe/Amsterdam" | "Europe/Andorra" | "Europe/Astrakhan" | "Europe/Athens" | "Europe/Belfast" | "Europe/Belgrade" | "Europe/Berlin" | "Europe/Bratislava" | "Europe/Brussels" | "Europe/Bucharest" | "Europe/Budapest" | "Europe/Busingen" | "Europe/Chisinau" | "Europe/Copenhagen" | "Europe/Dublin" | "Europe/Gibraltar" | "Europe/Guernsey" | "Europe/Helsinki" | "Europe/Isle_of_Man" | "Europe/Istanbul" | "Europe/Jersey" | "Europe/Kaliningrad" | "Europe/Kiev" | "Europe/Kirov" | "Europe/Kyiv" | "Europe/Lisbon" | "Europe/Ljubljana" | "Europe/London" | "Europe/Luxembourg" | "Europe/Madrid" | "Europe/Malta" | "Europe/Mariehamn" | "Europe/Minsk" | "Europe/Monaco" | "Europe/Moscow" | "Europe/Nicosia" | "Europe/Oslo" | "Europe/Paris" | "Europe/Podgorica" | "Europe/Prague" | "Europe/Riga" | "Europe/Rome" | "Europe/Samara" | "Europe/San_Marino" | "Europe/Sarajevo" | "Europe/Saratov" | "Europe/Simferopol" | "Europe/Skopje" | "Europe/Sofia" | "Europe/Stockholm" | "Europe/Tallinn" | "Europe/Tirane" | "Europe/Tiraspol" | "Europe/Ulyanovsk" | "Europe/Uzhgorod" | "Europe/Vaduz" | "Europe/Vatican" | "Europe/Vienna" | "Europe/Vilnius" | "Europe/Volgograd" | "Europe/Warsaw" | "Europe/Zagreb" | "Europe/Zaporozhye" | "Europe/Zurich" | "Factory" | "GB" | "GB-Eire" | "GMT" | "GMT+0" | "GMT-0" | "GMT0" | "Greenwich" | "HST" | "Hongkong" | "Iceland" | "Indian/Antananarivo" | "Indian/Chagos" | "Indian/Christmas" | "Indian/Cocos" | "Indian/Comoro" | "Indian/Kerguelen" | "Indian/Mahe" | "Indian/Maldives" | "Indian/Mauritius" | "Indian/Mayotte" | "Indian/Reunion" | "Iran" | "Israel" | "Jamaica" | "Japan" | "Kwajalein" | "Libya" | "MET" | "MST" | "MST7MDT" | "Mexico/BajaNorte" | "Mexico/BajaSur" | "Mexico/General" | "NZ" | "NZ-CHAT" | "Navajo" | "PRC" | "PST8PDT" | "Pacific/Apia" | "Pacific/Auckland" | "Pacific/Bougainville" | "Pacific/Chatham" | "Pacific/Chuuk" | "Pacific/Easter" | "Pacific/Efate" | "Pacific/Enderbury" | "Pacific/Fakaofo" | "Pacific/Fiji" | "Pacific/Funafuti" | "Pacific/Galapagos" | "Pacific/Gambier" | "Pacific/Guadalcanal" | "Pacific/Guam" | "Pacific/Honolulu" | "Pacific/Johnston" | "Pacific/Kanton" | "Pacific/Kiritimati" | "Pacific/Kosrae" | "Pacific/Kwajalein" | "Pacific/Majuro" | "Pacific/Marquesas" | "Pacific/Midway" | "Pacific/Nauru" | "Pacific/Niue" | "Pacific/Norfolk" | "Pacific/Noumea" | "Pacific/Pago_Pago" | "Pacific/Palau" | "Pacific/Pitcairn" | "Pacific/Pohnpei" | "Pacific/Ponape" | "Pacific/Port_Moresby" | "Pacific/Rarotonga" | "Pacific/Saipan" | "Pacific/Samoa" | "Pacific/Tahiti" | "Pacific/Tarawa" | "Pacific/Tongatapu" | "Pacific/Truk" | "Pacific/Wake" | "Pacific/Wallis" | "Pacific/Yap" | "Poland" | "Portugal" | "ROC" | "ROK" | "Singapore" | "Turkey" | "UCT" | "US/Alaska" | "US/Aleutian" | "US/Arizona" | "US/Central" | "US/East-Indiana" | "US/Eastern" | "US/Hawaii" | "US/Indiana-Starke" | "US/Michigan" | "US/Mountain" | "US/Pacific" | "US/Samoa" | "UTC" | "Universal" | "W-SU" | "WET" | "Zulu";
                /** @description Optional inclusive last period start date, exactly YYYY-MM-DD; must not precede from_date. Excludes unset deadlines. */
                until_date?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The current category's deadline periods at the supplied reference time. */
            200: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["DeadlineCalendar"];
                };
            };
            /** @description Invalid reference time, period, time zone, calendar date, period-start range or page. */
            400: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The current account no longer permits this operation. */
            403: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The application's category no longer exists. */
            404: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:deadline-preview": {
        parameters: {
            query: {
                /** @description Explicit reference time with complete clock and offset; normalized to UTC microseconds. */
                as_of: string;
                /** @description Optional minimum adjusted deadline minus reference time. Omission includes unset deadlines. */
                min_remaining?: string;
                /** @description Page number; canonical positive decimal integer. */
                p?: bigint;
                /** @description Normalized elapsed shift added to each present deadline; defaults to zero. */
                shift?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The category and deadline preview page at the supplied reference time. */
            200: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["DeadlinePreview"];
                };
            };
            /** @description Invalid deadline preview parameters, including a missing reference time. */
            400: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The current account no longer permits this operation. */
            403: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The application's category no longer exists. */
            404: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:ticket-raise-priority": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description A closed object with ids: 1 to 40 unique exact positive int64 JSON integers. The complete body is limited to 4096 bytes; duplicate members, numeric fractions/exponents, nulls, strings and trailing data are rejected. Duplicate/invalid IDs carry a zero-based index parameter. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["TicketPriorityRaise"];
            };
        };
        responses: {
            /** @description All selected tickets in input order, including unchanged priorities; one shared 1 MiB, depth 16 and 65536-value budget. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Ticket"][];
                };
            };
            /** @description Invalid selection; no ticket is changed. */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Forbidden */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description A selected ticket or its expected state is absent from the current category. */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The request exceeds 4096 bytes. */
            413: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Exactly one supported application/json Content-Type is required. */
            415: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:service-preview": {
        parameters: {
            query?: {
                /** @description Optional inclusive earliest adjusted start, with complete clock and explicit offset; normalized to UTC microseconds. Omission includes unset starts. */
                min_start?: string;
                /** @description Page number; canonical positive decimal integer. */
                p?: bigint;
                /** @description Normalized elapsed shift added to each complete UTC service start; defaults to zero. */
                shift?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The category and service schedule preview page. */
            200: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ServicePreview"];
                };
            };
            /** @description Invalid service preview parameters. */
            400: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The current account no longer permits this operation. */
            403: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The application's category no longer exists. */
            404: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    "helpdesk:ticket-summary": {
        parameters: {
            query?: {
                /** @description Minimum open tickets in each returned group; canonical nonnegative int64 decimal integer. */
                min_open?: bigint;
                /** @description Minimum open share in basis points, from 0 to 10000; 100 basis points equals one percent. Canonical decimal integer. */
                min_open_basis_points?: bigint;
                /** @description Page number; canonical positive decimal integer. */
                p?: bigint;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The current category and consistent filtered group page. */
            200: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TicketSummary"];
                };
            };
            /** @description Invalid summary query parameters. */
            400: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The current account no longer permits this operation. */
            403: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description The application's current category no longer exists. */
            404: {
                headers: {
                    /** @description Fresh masked CSRF token on authenticated safe handler responses; reuse with the HttpOnly CSRF cookie for unsafe methods. */
                    "X-Godj-Csrftoken"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["GoDjAPIError"];
                };
            };
            /** @description Internal server error. Internal causes are not exposed. */
            500: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
}


import { parseTree, visit, type Node as JSONNode, type ParseError } from "jsonc-parser";

type Shape =
  | { kind: "ref"; name: string }
  | { kind: "nullable"; item: Shape }
  | { kind: "object"; fields: Record<string, Shape>; required: string[] }
  | { kind: "array"; item: Shape; minItems?: number; maxItems?: number }
  | { kind: "json"; allowNull: boolean }
  | { kind: "int64" | "double"; minimum?: string; maximum?: string; enum?: string[] }
  | { kind: "string"; enum?: string[]; pattern?: string; minLength?: number; maxLength?: number; "x-godj-max-bytes"?: number; noNul?: boolean;
      decimal?: { digits: number; minExponent: number; maxExponent: number }; duration?: boolean; binaryBytes?: number;
      format?: "date" | "date-time" | "clock" | "uuid" }
  | { kind: "boolean" | "null" };

type QueryField = { kind: "int64" | "string" | "boolean"; required: boolean };
type IntegerHeader = { shape: Extract<Shape, { kind: "int64" | "double" }>; required: boolean;
  grammar?: "canonical-decimal" | "unsigned-digits"; maximumBytes?: number };
type OperationInput = { path?: object; query?: object; headers?: object; body?: unknown; csrfToken?: string };
type Route = {
  method: "get" | "head" | "options" | "post" | "patch" | "put" | "delete";
  pathParameters: Record<string, Shape>;
  headerParameters?: Record<string, IntegerHeader>;
  csrfHeader?: string;
  request?: { required: boolean; shape: Shape };
  path: string;
  query: Record<string, QueryField>;
  responses: Record<string, ({ media: string; body: Shape; maxContainers?: number } | { media: null }) &
    { integerHeaders?: Record<string, IntegerHeader> }>;
};
type ClientContract = { operations: Record<string, Route>; models: Record<string, Shape> };
export type ClientOptions = {
  baseURL?: string | URL;
  fetch?: typeof fetch;
  signal?: AbortSignal;
  maxResponseBytes?: number;
  maxRequestBytes?: number;
};
export type ClientResponse<R, H = {}> = {
  [S in keyof R & number]: {
    status: S;
    headers: Headers;
    integerHeaders: Readonly<S extends keyof H ? H[S] : {}>;
    body: R[S] extends { content: infer C } ? C[keyof C] : undefined;
  }
}[keyof R & number];

const minimumInt64 = -(1n << 63n);
const maximumInt64 = (1n << 63n) - 1n;
const utf8 = new TextEncoder();

function wireError(path: string, expected: string): never {
  throw new TypeError(`Invalid API value at ${path}: expected ${expected}`);
}

declare const documentBrand: unique symbol;
/** Validated JSON source, including the original spelling of every numeric token. */
export type JSONDocument = Readonly<{ text: string; [documentBrand]: true }>;
const documentSources = new WeakMap<object, string>();
const maxDocumentBytes = 1 << 20;

function boundContainers(text: string, limit: number) {
  let depth = 0;
  const enter = () => {
    if (++depth > limit) throw new RangeError("JSON exceeds the declared depth");
  };
  const leave = () => { depth--; };
  visit(text, { onObjectBegin: enter, onArrayBegin: enter, onObjectEnd: leave, onArrayEnd: leave });
}

function documentFromNode(root: JSONNode, source: string): JSONDocument {
  const raw = source.slice(root.offset, root.offset + root.length);
  if (raw.length > maxDocumentBytes || utf8.encode(raw).length > maxDocumentBytes) throw new RangeError("JSON document exceeds 1 MiB");
  let values = 0, bytes = 0;
  function stringSize(value: string) {
    if (/[\u0000\uD800-\uDFFF]/u.test(value)) throw new TypeError("Invalid JSON document string");
    let size = utf8.encode(JSON.stringify(value)).length;
    // The model counts the canonical encoding, including Go's HTML escaping.
    for (const char of value) {
      if (char === "<" || char === ">" || char === "&") size += 5;
      else if (char === "\u2028" || char === "\u2029") size += 3;
    }
    return size;
  }
  function measure(node: JSONNode, depth: number): void {
    if (depth > 64 || ++values > 65_536) throw new RangeError("JSON document exceeds its value budget");
    if (node.type === "object" || node.type === "array") {
      const children = node.children ?? [];
      if (children.length > 16_384) throw new RangeError("JSON document container is too large");
      bytes += 2 + Math.max(0, children.length - 1);
      if (node.type === "object") {
        const keys = new Set<string>();
        for (const property of children) {
          const [key, value] = property.children!;
          const name: string = key!.value;
          if (keys.has(name)) throw new TypeError("Duplicate JSON document property");
          keys.add(name);
          bytes += stringSize(name) + 1;
          measure(value!, depth + 1);
        }
      } else {
        for (const item of children) measure(item, depth + 1);
      }
    } else if (node.type === "string") bytes += stringSize(node.value);
    else {
      if (node.type === "number" && node.length > 4096) throw new RangeError("JSON number token is too long");
      bytes += node.length;
    }
    if (bytes > maxDocumentBytes) throw new RangeError("Canonical JSON document exceeds 1 MiB");
  }
  // The public serializer counts the root value as the first level.
  measure(root, 1);
  const value = Object.freeze({ text: raw }) as JSONDocument;
  documentSources.set(value, raw);
  return value;
}

export function jsonDocument(text: string): JSONDocument {
  if (typeof text !== "string") throw new TypeError("Expected JSON source text");
  if (text.length > maxDocumentBytes || utf8.encode(text).length > maxDocumentBytes) throw new RangeError("JSON document exceeds 1 MiB");
  boundContainers(text, 64);
  const errors: ParseError[] = [];
  const node = parseTree(text, errors, { disallowComments: true, allowTrailingComma: false });
  if (!node || errors.length) throw new TypeError("Expected one JSON value");
  return documentFromNode(node, text);
}

const monthLengths = [31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];

function validDate(value: string) {
  if (value.length !== 10 || !/^[0-9]{4}-[0-9]{2}-[0-9]{2}$/.test(value)) return false;
  const year = Number(value.slice(0, 4)), month = Number(value.slice(5, 7)), day = Number(value.slice(8));
  if (year === 0 || month < 1 || month > 12 || day < 1) return false;
  const leap = year % 400 === 0 || (year % 4 === 0 && year % 100 !== 0);
  return day <= (month === 2 && leap ? 29 : monthLengths[month - 1]!);
}

function validDateTime(value: string, response: boolean) {
  const day = value.slice(0, 10);
  if (!validDate(day)) return false;
  const clock = value.slice(10);
  const match = /^([Tt])([01][0-9]|2[0-3]):([0-5][0-9]):[0-5][0-9](?:\.([0-9]+))?([Zz]|[+-](?:[01][0-9]|2[0-3]):[0-5][0-9])$/.exec(clock);
  if (!match || match[0] !== clock) return false;
  const zone = match[5]!;
  if (response) return match[1] === "T" && match[4]?.length === 6 && zone === "Z";
  if (zone.length === 1) return true;
  // The server accepts local offsets only when the equivalent UTC year is still in range.
  const offset = (Number(zone.slice(1, 3)) * 60 + Number(zone.slice(4))) * (zone[0] === "-" ? -1 : 1);
  const utcMinute = Number(match[2]) * 60 + Number(match[3]) - offset;
  return (day !== "0001-01-01" || utcMinute >= 0) && (day !== "9999-12-31" || utcMinute < 24 * 60);
}

function checkString(value: string, schema: Extract<Shape, { kind: "string" }>, path: string, response = false) {
  if (/[\uD800-\uDFFF]/u.test(value)) return wireError(path, "Unicode scalar values");
  if (schema.format === "date" && !validDate(value)) return wireError(path, "a Gregorian date");
  if (schema.format === "uuid" && (value.length !== 36 || !/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/.test(value))) {
    return wireError(path, "a lowercase hyphenated UUID");
  }
  if (schema.format === "date-time" && !validDateTime(value, response)) {
    return wireError(path, response ? "a UTC instant with six fractional digits" : "a DateTime with an explicit offset in range");
  }
  if (response && schema.format === "clock" && !/^(?:[01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](?:\.(?!000000)[0-9]{6})?$/.test(value)) {
    return wireError(path, "a normalized microsecond clock");
  }
  if (schema.enum && !schema.enum.includes(value)) return wireError(path, "a declared string value");
  if (schema.binaryBytes !== undefined) {
    const pad = value.endsWith("==") ? 2 : value.endsWith("=") ? 1 : 0;
    if (value.length % 4 !== 0 || !/^[A-Za-z0-9+/]*={0,2}$/.test(value) || value.length / 4 * 3 - pad > schema.binaryBytes) {
      return wireError(path, "standard padded base64 within the decoded byte limit");
    }
    if (response && pad) {
      const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
      const last = alphabet.indexOf(value[value.length - pad - 1]!);
      if (last < 0 || (last & (pad === 2 ? 15 : 3)) !== 0) return wireError(path, "canonical base64 pad bits");
    }
  }
  if (schema.pattern && !new RegExp(schema.pattern, "u").test(value)) return wireError(path, "the declared string pattern");
  if (schema.minLength !== undefined || schema.maxLength !== undefined) {
    const length = Array.from(value).length;
    if (length < (schema.minLength ?? 0) || length > (schema.maxLength ?? Infinity)) return wireError(path, "the declared string length");
  }
  if (schema.noNul && value.includes("\0")) return wireError(path, "a string without NUL");
  const bytes = schema["x-godj-max-bytes"];
  if (bytes !== undefined && utf8.encode(value).length > bytes) return wireError(path, "the declared byte length");
  if (schema.decimal) {
    const [whole, fraction = ""] = value.replace(/^-/, "").split(".");
    const digits = whole! + fraction;
    const first = digits.search(/[1-9]/);
    if (first >= 0) {
      const exponent = whole!.length - first - 1;
      const significant = digits.slice(first).replace(/0+$/, "").length;
      if (significant > schema.decimal.digits || exponent < schema.decimal.minExponent || exponent > schema.decimal.maxExponent) {
        return wireError(path, "the declared exact decimal range");
      }
    }
  }
  if (schema.duration && value.endsWith(".000000")) return wireError(path, "a normalized duration");
  return value;
}

type Bounds = { minimum?: string; maximum?: string; enum?: string[] };

function checkInt64(n: bigint, bounds: Bounds, path: string) {
  if (n < minimumInt64 || n > maximumInt64 || (bounds.minimum !== undefined && n < BigInt(bounds.minimum)) ||
      (bounds.maximum !== undefined && n > BigInt(bounds.maximum))) return wireError(path, "the declared int64 range");
  if (bounds.enum && !bounds.enum.includes(String(n))) return wireError(path, "a declared int64 choice");
  return n;
}

function checkDouble(n: number, bounds: Bounds, path: string) {
  if (!Number.isFinite(n) || (bounds.minimum !== undefined && n < Number(bounds.minimum)) ||
      (bounds.maximum !== undefined && n > Number(bounds.maximum))) return wireError(path, "a finite number in range");
  return n;
}

function decodeValue(node: JSONNode, schema: Shape, models: ClientContract["models"], text: string, path: string): unknown {
  switch (schema.kind) {
    case "ref":
      return decodeValue(node, models[schema.name]!, models, text, path);
    case "nullable":
      return node.type === "null" ? null : decodeValue(node, schema.item, models, text, path);
    case "json":
      if (node.type === "null") return schema.allowNull ? null : wireError(path, "a non-null JSON document");
      return documentFromNode(node, text);
    case "null":
      return node.type === "null" ? null : wireError(path, "null");
    case "boolean":
      return node.type === "boolean" ? node.value : wireError(path, "boolean");
    case "string": {
      if (node.type !== "string") return wireError(path, "string");
      const value: string = node.value;
      return checkString(value, schema, path, true);
    }
    case "int64": {
      if (node.type !== "number" || node.length > 20) return wireError(path, "an int64 token");
      const token = text.slice(node.offset, node.offset + node.length);
      if (!/^-?(?:0|[1-9][0-9]*)$/.test(token)) return wireError(path, "an int64 token");
      return checkInt64(BigInt(token), schema, path);
    }
    case "double":
      return node.type === "number" ? checkDouble(node.value, schema, path) : wireError(path, "a JSON number");
    case "array": {
      const items = node.children ?? [];
      if (node.type !== "array" || items.length < (schema.minItems ?? 0) || items.length > (schema.maxItems ?? Infinity)) {
        return wireError(path, "an array of the declared length");
      }
      return items.map((item, index) => decodeValue(item, schema.item, models, text, `${path}[${index}]`));
    }
    case "object": {
      if (node.type !== "object") return wireError(path, "an object");
      const fields = new Map<string, unknown>();
      for (const property of node.children ?? []) {
        const [name, child] = property.children!;
        const key: string = name!.value;
        if (fields.has(key) || !Object.hasOwn(schema.fields, key)) return wireError(path, "unique declared properties");
        fields.set(key, decodeValue(child!, schema.fields[key]!, models, text, `${path}.${key}`));
      }
      for (const key of schema.required) {
        if (!fields.has(key)) return wireError(path, `required property ${key}`);
      }
      return Object.fromEntries(fields);
    }
  }
}

async function readText(response: Response, maximum: number): Promise<string> {
  if (!response.body) return "";
  const reader = response.body.getReader();
  const decoder = new TextDecoder("utf-8", { fatal: true });
  const chunks: string[] = [];
  let size = 0;
  try {
    for (;;) {
      const { value, done } = await reader.read();
      if (done) break;
      size += value.byteLength;
      if (size > maximum) {
        if (maximum === 0) throw new TypeError("Unexpected bytes in a no-content response");
        throw new RangeError("API response exceeds maxResponseBytes");
      }
      chunks.push(decoder.decode(value, { stream: true }));
    }
    chunks.push(decoder.decode());
    return chunks.join("");
  } catch (error) {
    await reader.cancel().catch(() => {});
    throw error;
  } finally {
    reader.releaseLock();
  }
}


function record(value: unknown, path: string): Record<string, unknown> {
  if (!value || typeof value !== "object" || Array.isArray(value)) return wireError(path, "an object");
  const prototype = Object.getPrototypeOf(value);
  if (prototype !== null && Object.getPrototypeOf(prototype) !== null) return wireError(path, "a plain object");
  return value as Record<string, unknown>;
}

function byteLimit(limit: number | undefined, option: string) {
  const bytes = limit ?? (1 << 20);
  if (!Number.isSafeInteger(bytes) || bytes < 1 || bytes > (8 << 20)) throw new RangeError("Invalid " + option);
  return bytes;
}

// JSON.stringify cannot emit a bigint as a JSON number. Write numeric tokens
// directly and let the same schema enforce both input and output value domains.
function encodeBody(value: unknown, schema: Shape, models: ClientContract["models"], limit: number) {
  const parts: string[] = [];
  let remaining = limit;
  function append(text: string) {
    const bytes = text.length > remaining ? Infinity : utf8.encode(text).byteLength;
    if (bytes > remaining) throw new RangeError("API request exceeds maxRequestBytes");
    remaining -= bytes;
    parts.push(text);
  }
  function write(item: unknown, field: Shape, path: string): void {
    switch (field.kind) {
      case "ref":
        return write(item, models[field.name]!, path);
      case "nullable":
        return item === null ? append("null") : write(item, field.item, path);
      case "json": {
        const raw = item === null ? "null" : item && typeof item === "object" ? documentSources.get(item) : undefined;
        if (raw === undefined || (raw === "null" && !field.allowNull)) return wireError(path, "a validated JSON document");
        return append(raw);
      }
      case "null":
        return item === null ? append("null") : wireError(path, "null");
      case "boolean":
        return typeof item === "boolean" ? append(String(item)) : wireError(path, "boolean");
      case "int64":
        return typeof item === "bigint" ? append(String(checkInt64(item, field, path))) : wireError(path, "int64 as bigint");
      case "double":
        if (typeof item !== "number") return wireError(path, "number");
        checkDouble(item, field, path);
        return append(Object.is(item, -0) ? "-0" : String(item));
      case "string":
        if (typeof item !== "string") return wireError(path, "string");
        if (item.length > remaining) throw new RangeError("API request exceeds maxRequestBytes");
        return append(JSON.stringify(checkString(item, field, path)));
      case "array":
        if (!Array.isArray(item) || item.length < (field.minItems ?? 0) || item.length > (field.maxItems ?? Infinity)) {
          return wireError(path, "an array of the declared length");
        }
        append("[");
        for (let i = 0; i < item.length; i++) {
          if (i) append(",");
          write(item[i], field.item, path + "[" + i + "]");
        }
        return append("]");
      case "object": {
        const object = record(item, path);
        for (const key of field.required) if (!Object.hasOwn(object, key)) return wireError(path, "required property " + key);
        append("{");
        let first = true;
        for (const key of Object.keys(object)) {
          if (!Object.hasOwn(field.fields, key)) return wireError(path, "declared properties");
          if (!first) append(",");
          first = false;
          append(JSON.stringify(key));
          append(":");
          write(object[key], field.fields[key]!, path + "." + key);
        }
        return append("}");
      }
    }
  }
  write(value, schema, "body");
  return parts.join("");
}

function requestURL(route: Route, input: OperationInput, base: string | URL | undefined) {
  const path = record(input.path === undefined ? {} : input.path, "path");
  if (Object.keys(path).some(key => !Object.hasOwn(route.pathParameters, key))) return wireError("path", "declared parameters");
  const resource = route.path.replace(/\{([A-Za-z_][A-Za-z0-9_]*)\}/g, (_, key: string) => {
    const segment = Object.hasOwn(path, key) ? path[key] : undefined;
    const field = route.pathParameters[key]!;
    if (field.kind === "int64" && typeof segment === "bigint") return String(checkInt64(segment, field, "path." + key));
    if (field.kind === "string" && typeof segment === "string" && segment !== "" && segment !== "." && segment !== ".." && !/[/\\\0]/.test(segment)) {
      return encodeURIComponent(checkString(segment, field, "path." + key));
    }
    return wireError("path." + key, "a valid " + field.kind + " segment");
  });
  const origin = base ?? globalThis.location?.origin;
  if (!origin) throw new TypeError("A baseURL is required outside a browser");
  const url = new URL(resource, origin);
  if (!["http:", "https:"].includes(url.protocol) || url.username || url.password ||
      (globalThis.location && url.origin !== globalThis.location.origin)) throw new TypeError("Expected a same-origin API URL");
  const query = record(input.query === undefined ? {} : input.query, "query");
  for (const [key, field] of Object.entries(route.query)) {
    if (field.required && (!Object.hasOwn(query, key) || query[key] === undefined)) return wireError("query", "required parameter " + key);
  }
  for (const [key, value] of Object.entries(query)) {
    if (!Object.hasOwn(route.query, key)) return wireError("query", "declared parameters");
    if (value === undefined) continue;
    const kind = route.query[key]!.kind;
    if (kind === "int64") {
      if (typeof value !== "bigint") return wireError("query." + key, "int64 as bigint");
      checkInt64(value, {}, "query." + key);
    } else if (typeof value !== kind) {
      return wireError("query." + key, kind);
    } else if (typeof value === "string") {
      checkString(value, { kind: "string" }, "query." + key);
    }
    url.searchParams.set(key, String(value));
  }
  return url;
}

function setIntegerHeaders(headers: Headers, fields: Route["headerParameters"], supplied: unknown) {
  if (!fields && supplied === undefined) return;
  const values = supplied === undefined ? {} : record(supplied, "headers");
  for (const name of Object.keys(values)) {
    if (!fields || !Object.hasOwn(fields, name)) wireError("headers." + name, "a declared header parameter");
  }
  for (const [name, field] of Object.entries(fields ?? {})) {
    const path = "headers." + name;
    if (!Object.hasOwn(values, name)) {
      if (field.required) wireError(path, "a required header");
      continue;
    }
    const value = values[name];
    if (typeof value !== "bigint") return wireError(path, "an int64 as bigint");
    const text = String(checkInt64(value, field.shape, path));
    if (field.maximumBytes !== undefined && text.length > field.maximumBytes) wireError(path, "the declared header byte limit");
    headers.set(name, text);
  }
}

const noIntegerHeaders: Readonly<Record<string, bigint>> = Object.freeze(Object.create(null));

function readIntegerHeaders(headers: Headers, fields: Route["headerParameters"]) {
  if (!fields) return noIntegerHeaders;
  const values: Record<string, bigint> = Object.create(null);
  for (const [name, field] of Object.entries(fields)) {
    const text = headers.get(name), path = "headers." + name;
    if (text === null) {
      if (field.required) wireError(path, "a required response header");
      continue;
    }
    if (field.maximumBytes !== undefined && text.length > field.maximumBytes) wireError(path, "the declared header byte limit");
    // Bound the magnitude before converting it, even for a zero-padded field.
    const match = /^([+-]?)0*([0-9]{1,19})$(?![\s\S])/.exec(text);
    if (!match) return wireError(path, "one decimal int64 field");
    const value = checkInt64(BigInt(match[1]! + match[2]!), field.shape, path);
    if ((field.grammar === "canonical-decimal" && String(value) !== text) ||
        (field.grammar === "unsigned-digits" && match[1])) wireError(path, "the declared integer grammar");
    values[name] = value;
  }
  return Object.freeze(values);
}

async function sendRequest(contract: ClientContract, operation: string, input: OperationInput, options: ClientOptions) {
  if (!Object.hasOwn(contract.operations, operation)) throw new TypeError("Unknown API operation");
  if (Object.keys(record(input, "input")).some(key => !["path", "query", "headers", "body", "csrfToken"].includes(key))) {
    return wireError("input", "declared arguments");
  }
  options.signal?.throwIfAborted();
  const route = contract.operations[operation]!;
  const url = requestURL(route, input, options.baseURL);
  const headers = new Headers({ Accept: "application/json" });
  setIntegerHeaders(headers, route.headerParameters, input.headers);
  if (route.csrfHeader) {
    if (!Object.hasOwn(input, "csrfToken") || typeof input.csrfToken !== "string" || !input.csrfToken.trim()) {
      return wireError("csrfToken", "the token from an authenticated safe response");
    }
    headers.set(route.csrfHeader, input.csrfToken);
  } else if (Object.hasOwn(input, "csrfToken")) {
    return wireError("input", "no CSRF token for this operation");
  }
  let body: string | null = null;
  const requestLimit = byteLimit(options.maxRequestBytes, "maxRequestBytes");
  if (Object.hasOwn(input, "body")) {
    if (!route.request) return wireError("input", "no body for this operation");
    body = encodeBody(input.body, route.request.shape, contract.models, requestLimit);
    headers.set("Content-Type", "application/json");
  } else if (route.request?.required) {
    return wireError("input", "required request body");
  }
  const maximum = byteLimit(options.maxResponseBytes, "maxResponseBytes");
  const send = options.fetch ?? globalThis.fetch;
  const response = await send(url, { method: route.method.toUpperCase(), headers, body,
    credentials: "same-origin", redirect: "error", signal: options.signal ?? null });
  const declared = route.responses[response.status];
  let integerHeaders;
  try {
    integerHeaders = readIntegerHeaders(response.headers, declared?.integerHeaders);
  } catch (error) {
    await response.body?.cancel().catch(() => {});
    throw error;
  }
  if (declared?.media === null) {
    // A bodyless response may expose an empty stream. HEAD may also carry
    // Content-Length and Content-Type for the corresponding GET.
    await readText(response, 0);
    return { status: response.status, headers: response.headers, integerHeaders, body: undefined };
  }
  if (!declared || !declared.media || response.headers.get("content-type")?.split(";")[0]?.trim().toLowerCase() !== declared.media) {
    await response.body?.cancel();
    throw new TypeError("Undeclared API response for " + operation + " (" + response.status + ")");
  }
  const text = await readText(response, maximum);
  if (declared.maxContainers !== undefined) boundContainers(text, declared.maxContainers);
  const errors: ParseError[] = [];
  const node = declared.media === "application/json"
    ? parseTree(text, errors, { disallowComments: true, allowTrailingComma: false })
    : { type: "string" as const, value: text, offset: 0, length: text.length };
  if (!node || errors.length) return wireError("response", "JSON");
  return { status: response.status, headers: response.headers, integerHeaders, body: decodeValue(node, declared.body, contract.models, text, "response") };
}

const routes: ClientContract = JSON.parse("{\"operations\":{\"helpdesk:label-list\":{\"path\":\"/api/labels/\",\"method\":\"get\",\"pathParameters\":{},\"query\":{\"limit\":{\"kind\":\"int64\",\"required\":false},\"offset\":{\"kind\":\"int64\",\"required\":false},\"search\":{\"kind\":\"string\",\"required\":false}},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"LabelList\"}},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:label-create\":{\"path\":\"/api/labels/\",\"method\":\"post\",\"pathParameters\":{},\"query\":{},\"csrfHeader\":\"X-Godj-Csrftoken\",\"request\":{\"required\":true,\"shape\":{\"kind\":\"ref\",\"name\":\"LabelCreate\"}},\"responses\":{\"201\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"Label\"}},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"413\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"415\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:label-ensure\":{\"path\":\"/api/labels/ensure/\",\"method\":\"post\",\"pathParameters\":{},\"query\":{},\"csrfHeader\":\"X-Godj-Csrftoken\",\"request\":{\"required\":true,\"shape\":{\"kind\":\"ref\",\"name\":\"LabelCreate\"}},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"LabelEnsureResult\"}},\"201\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"LabelEnsureResult\"}},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"413\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"415\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:label-usage\":{\"path\":\"/api/labels/usage/\",\"method\":\"get\",\"pathParameters\":{},\"query\":{\"p\":{\"kind\":\"int64\",\"required\":false},\"usage\":{\"kind\":\"string\",\"required\":false},\"factor\":{\"kind\":\"string\",\"required\":false},\"delta\":{\"kind\":\"string\",\"required\":false},\"elapsed_factor\":{\"kind\":\"string\",\"required\":false},\"elapsed_divisor\":{\"kind\":\"string\",\"required\":false}},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"LabelUsage\"}},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:label-delete\":{\"path\":\"/api/labels/{id}/\",\"method\":\"delete\",\"pathParameters\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"}},\"query\":{},\"csrfHeader\":\"X-Godj-Csrftoken\",\"responses\":{\"204\":{\"media\":null},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:label-detail\":{\"path\":\"/api/labels/{id}/\",\"method\":\"get\",\"pathParameters\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"}},\"query\":{},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"Label\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:label-patch\":{\"path\":\"/api/labels/{id}/\",\"method\":\"patch\",\"pathParameters\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"}},\"query\":{},\"csrfHeader\":\"X-Godj-Csrftoken\",\"request\":{\"required\":true,\"shape\":{\"kind\":\"ref\",\"name\":\"LabelPatch\"}},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"Label\"}},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"413\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"415\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:label-update\":{\"path\":\"/api/labels/{id}/\",\"method\":\"put\",\"pathParameters\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"}},\"query\":{},\"csrfHeader\":\"X-Godj-Csrftoken\",\"request\":{\"required\":true,\"shape\":{\"kind\":\"ref\",\"name\":\"LabelUpdate\"}},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"Label\"}},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"413\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"415\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:ticket-list\":{\"path\":\"/api/tickets/\",\"method\":\"get\",\"pathParameters\":{},\"query\":{\"search\":{\"kind\":\"string\",\"required\":false},\"source\":{\"kind\":\"string\",\"required\":false}},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"array\",\"item\":{\"kind\":\"ref\",\"name\":\"Ticket\"}},\"maxContainers\":66},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:ticket-create\":{\"path\":\"/api/tickets/\",\"method\":\"post\",\"pathParameters\":{},\"query\":{},\"csrfHeader\":\"X-Godj-Csrftoken\",\"request\":{\"required\":true,\"shape\":{\"kind\":\"ref\",\"name\":\"TicketCreate\"}},\"responses\":{\"201\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"Ticket\"},\"maxContainers\":65},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"413\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"415\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:ticket-bulk-update\":{\"path\":\"/api/tickets/bulk/\",\"method\":\"patch\",\"pathParameters\":{},\"query\":{},\"csrfHeader\":\"X-Godj-Csrftoken\",\"request\":{\"required\":true,\"shape\":{\"kind\":\"array\",\"item\":{\"kind\":\"ref\",\"name\":\"TicketBulkPatch\"},\"minItems\":1,\"maxItems\":40}},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"array\",\"item\":{\"kind\":\"ref\",\"name\":\"Ticket\"},\"minItems\":1,\"maxItems\":40},\"maxContainers\":66},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"413\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"415\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:ticket-bulk-create\":{\"path\":\"/api/tickets/bulk/\",\"method\":\"post\",\"pathParameters\":{},\"query\":{},\"csrfHeader\":\"X-Godj-Csrftoken\",\"request\":{\"required\":true,\"shape\":{\"kind\":\"array\",\"item\":{\"kind\":\"ref\",\"name\":\"TicketCreate\"},\"minItems\":1,\"maxItems\":40}},\"responses\":{\"201\":{\"media\":\"application/json\",\"body\":{\"kind\":\"array\",\"item\":{\"kind\":\"ref\",\"name\":\"Ticket\"},\"minItems\":1,\"maxItems\":40},\"maxContainers\":66},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"413\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"415\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:deadline-calendar\":{\"path\":\"/api/tickets/deadline-calendar/\",\"method\":\"get\",\"pathParameters\":{},\"query\":{\"p\":{\"kind\":\"int64\",\"required\":false},\"as_of\":{\"kind\":\"string\",\"required\":true},\"period\":{\"kind\":\"string\",\"required\":false},\"time_zone\":{\"kind\":\"string\",\"required\":false},\"from_date\":{\"kind\":\"string\",\"required\":false},\"until_date\":{\"kind\":\"string\",\"required\":false}},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"DeadlineCalendar\"}},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:deadline-preview\":{\"path\":\"/api/tickets/deadline-preview/\",\"method\":\"get\",\"pathParameters\":{},\"query\":{\"p\":{\"kind\":\"int64\",\"required\":false},\"as_of\":{\"kind\":\"string\",\"required\":true},\"shift\":{\"kind\":\"string\",\"required\":false},\"min_remaining\":{\"kind\":\"string\",\"required\":false}},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"DeadlinePreview\"}},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:ticket-raise-priority\":{\"path\":\"/api/tickets/raise-priority/\",\"method\":\"post\",\"pathParameters\":{},\"query\":{},\"csrfHeader\":\"X-Godj-Csrftoken\",\"request\":{\"required\":true,\"shape\":{\"kind\":\"ref\",\"name\":\"TicketPriorityRaise\"}},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"array\",\"item\":{\"kind\":\"ref\",\"name\":\"Ticket\"},\"minItems\":1,\"maxItems\":40},\"maxContainers\":66},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"413\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"415\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:service-preview\":{\"path\":\"/api/tickets/service-preview/\",\"method\":\"get\",\"pathParameters\":{},\"query\":{\"p\":{\"kind\":\"int64\",\"required\":false},\"shift\":{\"kind\":\"string\",\"required\":false},\"min_start\":{\"kind\":\"string\",\"required\":false}},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"ServicePreview\"}},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:ticket-summary\":{\"path\":\"/api/tickets/summary/\",\"method\":\"get\",\"pathParameters\":{},\"query\":{\"p\":{\"kind\":\"int64\",\"required\":false},\"min_open\":{\"kind\":\"int64\",\"required\":false},\"min_open_basis_points\":{\"kind\":\"int64\",\"required\":false}},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"TicketSummary\"}},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:ticket-delete\":{\"path\":\"/api/tickets/{id}/\",\"method\":\"delete\",\"pathParameters\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"}},\"query\":{},\"csrfHeader\":\"X-Godj-Csrftoken\",\"responses\":{\"204\":{\"media\":null},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:ticket-detail\":{\"path\":\"/api/tickets/{id}/\",\"method\":\"get\",\"pathParameters\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"}},\"query\":{},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"TicketDetail\"},\"maxContainers\":66},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:ticket-patch\":{\"path\":\"/api/tickets/{id}/\",\"method\":\"patch\",\"pathParameters\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"}},\"query\":{},\"csrfHeader\":\"X-Godj-Csrftoken\",\"request\":{\"required\":true,\"shape\":{\"kind\":\"ref\",\"name\":\"TicketPatch\"}},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"Ticket\"},\"maxContainers\":65},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"413\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"415\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}},\"helpdesk:ticket-update\":{\"path\":\"/api/tickets/{id}/\",\"method\":\"put\",\"pathParameters\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"}},\"query\":{},\"csrfHeader\":\"X-Godj-Csrftoken\",\"request\":{\"required\":true,\"shape\":{\"kind\":\"ref\",\"name\":\"TicketUpdate\"}},\"responses\":{\"200\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"Ticket\"},\"maxContainers\":65},\"400\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"403\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"404\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"413\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"415\":{\"media\":\"application/json\",\"body\":{\"kind\":\"ref\",\"name\":\"GoDjAPIError\"}},\"500\":{\"media\":\"text/plain\",\"body\":{\"kind\":\"string\"}}}}},\"models\":{\"Label\":{\"kind\":\"object\",\"fields\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"},\"name\":{\"kind\":\"string\",\"maxLength\":64},\"category\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"}},\"required\":[\"id\",\"name\",\"category\"]},\"LabelList\":{\"kind\":\"object\",\"fields\":{\"items\":{\"kind\":\"array\",\"item\":{\"kind\":\"ref\",\"name\":\"Label\"},\"minItems\":0,\"maxItems\":100},\"count\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"limit\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"100\"},\"offset\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"2147483647\"}},\"required\":[\"items\",\"count\",\"limit\",\"offset\"]},\"GoDjAPIError\":{\"kind\":\"object\",\"fields\":{\"code\":{\"kind\":\"string\"},\"errors\":{\"kind\":\"array\",\"item\":{\"kind\":\"object\",\"fields\":{\"field\":{\"kind\":\"string\"},\"code\":{\"kind\":\"string\"},\"params\":{\"kind\":\"array\",\"item\":{\"kind\":\"object\",\"fields\":{\"key\":{\"kind\":\"string\"},\"value\":{\"kind\":\"string\"}},\"required\":[\"key\",\"value\"]}}},\"required\":[\"field\",\"code\",\"params\"]}}},\"required\":[\"code\",\"errors\"]},\"LabelCreate\":{\"kind\":\"object\",\"fields\":{\"name\":{\"kind\":\"string\"}},\"required\":[\"name\"]},\"LabelEnsureResult\":{\"kind\":\"object\",\"fields\":{\"label\":{\"kind\":\"ref\",\"name\":\"Label\"},\"created\":{\"kind\":\"boolean\"}},\"required\":[\"label\",\"created\"]},\"CategorySummary\":{\"kind\":\"object\",\"fields\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"},\"name\":{\"kind\":\"string\"}},\"required\":[\"id\",\"name\"]},\"LabelUsage\":{\"kind\":\"object\",\"fields\":{\"category\":{\"kind\":\"ref\",\"name\":\"CategorySummary\"},\"page\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"50001\"},\"page_size\":{\"kind\":\"int64\",\"minimum\":\"20\",\"maximum\":\"20\"},\"previous_page\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"50000\"},\"next_page\":{\"kind\":\"int64\",\"minimum\":\"2\",\"maximum\":\"50001\"},\"usage\":{\"kind\":\"string\"},\"factor\":{\"kind\":\"string\",\"minLength\":1,\"maxLength\":2002,\"pattern\":\"^-?(0|[1-9][0-9]*)(\\\\.[0-9]*[1-9])?$\",\"decimal\":{\"digits\":1000,\"minExponent\":-1000,\"maxExponent\":1000}},\"delta\":{\"kind\":\"string\",\"minLength\":1,\"maxLength\":2002,\"pattern\":\"^-?(0|[1-9][0-9]*)(\\\\.[0-9]*[1-9])?$\",\"decimal\":{\"digits\":1000,\"minExponent\":-1000,\"maxExponent\":1000}},\"elapsed_factor\":{\"kind\":\"string\",\"minLength\":1,\"maxLength\":2002,\"pattern\":\"^-?(0|[1-9][0-9]*)(\\\\.[0-9]*[1-9])?$\",\"decimal\":{\"digits\":1000,\"minExponent\":-1000,\"maxExponent\":1000}},\"elapsed_divisor\":{\"kind\":\"string\",\"minLength\":1,\"maxLength\":2002,\"pattern\":\"^-?(0|[1-9][0-9]*)(\\\\.[0-9]*[1-9])?$\",\"decimal\":{\"digits\":1000,\"minExponent\":-1000,\"maxExponent\":1000}},\"total_labels\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"results\":{\"kind\":\"array\",\"item\":{\"kind\":\"object\",\"fields\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"9223372036854775807\"},\"name\":{\"kind\":\"string\"},\"total\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"open\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"closed\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"expected_cost_total\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":1,\"maxLength\":2002,\"pattern\":\"^-?(0|[1-9][0-9]*)(\\\\.[0-9]*[1-9])?$\",\"decimal\":{\"digits\":1000,\"minExponent\":-1000,\"maxExponent\":1000}}},\"adjusted_cost_total\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":1,\"maxLength\":2002,\"pattern\":\"^-?(0|[1-9][0-9]*)(\\\\.[0-9]*[1-9])?$\",\"decimal\":{\"digits\":1000,\"minExponent\":-1000,\"maxExponent\":1000}}},\"effort_average\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"double\",\"minimum\":\"-1.7976931348623157e+308\",\"maximum\":\"1.7976931348623157e+308\"}},\"elapsed_total\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":26,\"pattern\":\"^(-?[1-9][0-9]{0,8} )?([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\",\"duration\":true}},\"adjusted_elapsed_total\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":26,\"pattern\":\"^(-?[1-9][0-9]{0,8} )?([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\",\"duration\":true}}},\"required\":[\"id\",\"name\",\"total\",\"open\",\"closed\",\"expected_cost_total\",\"adjusted_cost_total\",\"effort_average\",\"elapsed_total\",\"adjusted_elapsed_total\"]},\"minItems\":0,\"maxItems\":20}},\"required\":[\"category\",\"page\",\"page_size\",\"usage\",\"factor\",\"delta\",\"elapsed_factor\",\"elapsed_divisor\",\"total_labels\",\"results\"]},\"LabelPatch\":{\"kind\":\"object\",\"fields\":{\"name\":{\"kind\":\"string\"}},\"required\":[]},\"LabelUpdate\":{\"kind\":\"object\",\"fields\":{\"name\":{\"kind\":\"string\"}},\"required\":[\"name\"]},\"Ticket\":{\"kind\":\"object\",\"fields\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"},\"subject\":{\"kind\":\"string\",\"maxLength\":120},\"details\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"maxLength\":400}},\"closed\":{\"kind\":\"boolean\"},\"category\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"},\"priority\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"}},\"resolution\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\"}},\"due_at\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date-time\"}},\"reviewed\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"boolean\"}},\"service_on\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date\"}},\"service_at\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":15,\"format\":\"clock\",\"pattern\":\"^([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\"}},\"elapsed\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":26,\"pattern\":\"^(-?[1-9][0-9]{0,8} )?([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\",\"duration\":true}},\"effort\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"double\",\"minimum\":\"-1.7976931348623157e+308\",\"maximum\":\"1.7976931348623157e+308\"}},\"expected_cost\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":4,\"maxLength\":16,\"pattern\":\"^-?(0|[1-9][0-9]{0,11})\\\\.[0-9]{2}$\"}},\"external_reference\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":36,\"maxLength\":36,\"format\":\"uuid\",\"pattern\":\"^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$\"}},\"external_payload\":{\"kind\":\"json\",\"allowNull\":true},\"external_payload_digest\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"maxLength\":1398104,\"binaryBytes\":1048576}},\"external_url\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"maxLength\":200}},\"labels\":{\"kind\":\"array\",\"item\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"}}},\"required\":[\"id\",\"subject\",\"details\",\"closed\",\"category\",\"priority\",\"resolution\",\"due_at\",\"reviewed\",\"service_on\",\"service_at\",\"elapsed\",\"effort\",\"expected_cost\",\"external_reference\",\"external_payload\",\"external_payload_digest\",\"external_url\",\"labels\"]},\"TicketCreate\":{\"kind\":\"object\",\"fields\":{\"subject\":{\"kind\":\"string\"},\"details\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\"}},\"closed\":{\"kind\":\"boolean\"},\"priority\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\",\"enum\":[\"1\",\"0\",\"-1\"]}},\"resolution\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\"}},\"due_at\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date-time\"}},\"reviewed\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"boolean\"}},\"service_on\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date\"}},\"service_at\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":15,\"format\":\"clock\",\"pattern\":\"^([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\"}},\"elapsed\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":26,\"pattern\":\"^(-?[1-9][0-9]{0,8} )?([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\",\"duration\":true}},\"effort\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"double\",\"minimum\":\"-1.7976931348623157e+308\",\"maximum\":\"1.7976931348623157e+308\"}},\"expected_cost\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":4,\"maxLength\":16,\"pattern\":\"^-?(0|[1-9][0-9]{0,11})\\\\.[0-9]{2}$\"}},\"external_reference\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":36,\"maxLength\":36,\"format\":\"uuid\",\"pattern\":\"^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$\"}},\"external_payload\":{\"kind\":\"json\",\"allowNull\":true},\"external_url\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\"}},\"labels\":{\"kind\":\"array\",\"item\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"}}},\"required\":[\"subject\"]},\"TicketBulkPatch\":{\"kind\":\"object\",\"fields\":{\"subject\":{\"kind\":\"string\"},\"details\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\"}},\"closed\":{\"kind\":\"boolean\"},\"priority\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\",\"enum\":[\"1\",\"0\",\"-1\"]}},\"resolution\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\"}},\"due_at\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date-time\"}},\"reviewed\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"boolean\"}},\"service_on\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date\"}},\"service_at\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":15,\"format\":\"clock\",\"pattern\":\"^([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\"}},\"elapsed\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":26,\"pattern\":\"^(-?[1-9][0-9]{0,8} )?([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\",\"duration\":true}},\"effort\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"double\",\"minimum\":\"-1.7976931348623157e+308\",\"maximum\":\"1.7976931348623157e+308\"}},\"expected_cost\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":4,\"maxLength\":16,\"pattern\":\"^-?(0|[1-9][0-9]{0,11})\\\\.[0-9]{2}$\"}},\"external_reference\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":36,\"maxLength\":36,\"format\":\"uuid\",\"pattern\":\"^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$\"}},\"external_payload\":{\"kind\":\"json\",\"allowNull\":true},\"external_url\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\"}},\"labels\":{\"kind\":\"array\",\"item\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"}},\"id\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"9223372036854775807\"}},\"required\":[\"id\"]},\"DeadlineCalendar\":{\"kind\":\"object\",\"fields\":{\"category\":{\"kind\":\"ref\",\"name\":\"CategorySummary\"},\"page\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"50001\"},\"page_size\":{\"kind\":\"int64\",\"minimum\":\"20\",\"maximum\":\"20\"},\"as_of\":{\"kind\":\"string\",\"format\":\"date-time\"},\"period\":{\"kind\":\"string\",\"enum\":[\"day\",\"week\",\"month\",\"quarter\",\"year\"]},\"time_zone\":{\"kind\":\"string\",\"minLength\":1,\"maxLength\":32,\"x-godj-max-bytes\":32,\"enum\":[\"Africa/Abidjan\",\"Africa/Accra\",\"Africa/Addis_Ababa\",\"Africa/Algiers\",\"Africa/Asmara\",\"Africa/Asmera\",\"Africa/Bamako\",\"Africa/Bangui\",\"Africa/Banjul\",\"Africa/Bissau\",\"Africa/Blantyre\",\"Africa/Brazzaville\",\"Africa/Bujumbura\",\"Africa/Cairo\",\"Africa/Casablanca\",\"Africa/Ceuta\",\"Africa/Conakry\",\"Africa/Dakar\",\"Africa/Dar_es_Salaam\",\"Africa/Djibouti\",\"Africa/Douala\",\"Africa/El_Aaiun\",\"Africa/Freetown\",\"Africa/Gaborone\",\"Africa/Harare\",\"Africa/Johannesburg\",\"Africa/Juba\",\"Africa/Kampala\",\"Africa/Khartoum\",\"Africa/Kigali\",\"Africa/Kinshasa\",\"Africa/Lagos\",\"Africa/Libreville\",\"Africa/Lome\",\"Africa/Luanda\",\"Africa/Lubumbashi\",\"Africa/Lusaka\",\"Africa/Malabo\",\"Africa/Maputo\",\"Africa/Maseru\",\"Africa/Mbabane\",\"Africa/Mogadishu\",\"Africa/Monrovia\",\"Africa/Nairobi\",\"Africa/Ndjamena\",\"Africa/Niamey\",\"Africa/Nouakchott\",\"Africa/Ouagadougou\",\"Africa/Porto-Novo\",\"Africa/Sao_Tome\",\"Africa/Timbuktu\",\"Africa/Tripoli\",\"Africa/Tunis\",\"Africa/Windhoek\",\"America/Adak\",\"America/Anchorage\",\"America/Anguilla\",\"America/Antigua\",\"America/Araguaina\",\"America/Argentina/Buenos_Aires\",\"America/Argentina/Catamarca\",\"America/Argentina/ComodRivadavia\",\"America/Argentina/Cordoba\",\"America/Argentina/Jujuy\",\"America/Argentina/La_Rioja\",\"America/Argentina/Mendoza\",\"America/Argentina/Rio_Gallegos\",\"America/Argentina/Salta\",\"America/Argentina/San_Juan\",\"America/Argentina/San_Luis\",\"America/Argentina/Tucuman\",\"America/Argentina/Ushuaia\",\"America/Aruba\",\"America/Asuncion\",\"America/Atikokan\",\"America/Atka\",\"America/Bahia\",\"America/Bahia_Banderas\",\"America/Barbados\",\"America/Belem\",\"America/Belize\",\"America/Blanc-Sablon\",\"America/Boa_Vista\",\"America/Bogota\",\"America/Boise\",\"America/Buenos_Aires\",\"America/Cambridge_Bay\",\"America/Campo_Grande\",\"America/Cancun\",\"America/Caracas\",\"America/Catamarca\",\"America/Cayenne\",\"America/Cayman\",\"America/Chicago\",\"America/Chihuahua\",\"America/Ciudad_Juarez\",\"America/Coral_Harbour\",\"America/Cordoba\",\"America/Costa_Rica\",\"America/Coyhaique\",\"America/Creston\",\"America/Cuiaba\",\"America/Curacao\",\"America/Danmarkshavn\",\"America/Dawson\",\"America/Dawson_Creek\",\"America/Denver\",\"America/Detroit\",\"America/Dominica\",\"America/Edmonton\",\"America/Eirunepe\",\"America/El_Salvador\",\"America/Ensenada\",\"America/Fort_Nelson\",\"America/Fort_Wayne\",\"America/Fortaleza\",\"America/Glace_Bay\",\"America/Godthab\",\"America/Goose_Bay\",\"America/Grand_Turk\",\"America/Grenada\",\"America/Guadeloupe\",\"America/Guatemala\",\"America/Guayaquil\",\"America/Guyana\",\"America/Halifax\",\"America/Havana\",\"America/Hermosillo\",\"America/Indiana/Indianapolis\",\"America/Indiana/Knox\",\"America/Indiana/Marengo\",\"America/Indiana/Petersburg\",\"America/Indiana/Tell_City\",\"America/Indiana/Vevay\",\"America/Indiana/Vincennes\",\"America/Indiana/Winamac\",\"America/Indianapolis\",\"America/Inuvik\",\"America/Iqaluit\",\"America/Jamaica\",\"America/Jujuy\",\"America/Juneau\",\"America/Kentucky/Louisville\",\"America/Kentucky/Monticello\",\"America/Knox_IN\",\"America/Kralendijk\",\"America/La_Paz\",\"America/Lima\",\"America/Los_Angeles\",\"America/Louisville\",\"America/Lower_Princes\",\"America/Maceio\",\"America/Managua\",\"America/Manaus\",\"America/Marigot\",\"America/Martinique\",\"America/Matamoros\",\"America/Mazatlan\",\"America/Mendoza\",\"America/Menominee\",\"America/Merida\",\"America/Metlakatla\",\"America/Mexico_City\",\"America/Miquelon\",\"America/Moncton\",\"America/Monterrey\",\"America/Montevideo\",\"America/Montreal\",\"America/Montserrat\",\"America/Nassau\",\"America/New_York\",\"America/Nipigon\",\"America/Nome\",\"America/Noronha\",\"America/North_Dakota/Beulah\",\"America/North_Dakota/Center\",\"America/North_Dakota/New_Salem\",\"America/Nuuk\",\"America/Ojinaga\",\"America/Panama\",\"America/Pangnirtung\",\"America/Paramaribo\",\"America/Phoenix\",\"America/Port-au-Prince\",\"America/Port_of_Spain\",\"America/Porto_Acre\",\"America/Porto_Velho\",\"America/Puerto_Rico\",\"America/Punta_Arenas\",\"America/Rainy_River\",\"America/Rankin_Inlet\",\"America/Recife\",\"America/Regina\",\"America/Resolute\",\"America/Rio_Branco\",\"America/Rosario\",\"America/Santa_Isabel\",\"America/Santarem\",\"America/Santiago\",\"America/Santo_Domingo\",\"America/Sao_Paulo\",\"America/Scoresbysund\",\"America/Shiprock\",\"America/Sitka\",\"America/St_Barthelemy\",\"America/St_Johns\",\"America/St_Kitts\",\"America/St_Lucia\",\"America/St_Thomas\",\"America/St_Vincent\",\"America/Swift_Current\",\"America/Tegucigalpa\",\"America/Thule\",\"America/Thunder_Bay\",\"America/Tijuana\",\"America/Toronto\",\"America/Tortola\",\"America/Vancouver\",\"America/Virgin\",\"America/Whitehorse\",\"America/Winnipeg\",\"America/Yakutat\",\"America/Yellowknife\",\"Antarctica/Casey\",\"Antarctica/Davis\",\"Antarctica/DumontDUrville\",\"Antarctica/Macquarie\",\"Antarctica/Mawson\",\"Antarctica/McMurdo\",\"Antarctica/Palmer\",\"Antarctica/Rothera\",\"Antarctica/South_Pole\",\"Antarctica/Syowa\",\"Antarctica/Troll\",\"Antarctica/Vostok\",\"Arctic/Longyearbyen\",\"Asia/Aden\",\"Asia/Almaty\",\"Asia/Amman\",\"Asia/Anadyr\",\"Asia/Aqtau\",\"Asia/Aqtobe\",\"Asia/Ashgabat\",\"Asia/Ashkhabad\",\"Asia/Atyrau\",\"Asia/Baghdad\",\"Asia/Bahrain\",\"Asia/Baku\",\"Asia/Bangkok\",\"Asia/Barnaul\",\"Asia/Beirut\",\"Asia/Bishkek\",\"Asia/Brunei\",\"Asia/Calcutta\",\"Asia/Chita\",\"Asia/Choibalsan\",\"Asia/Chongqing\",\"Asia/Chungking\",\"Asia/Colombo\",\"Asia/Dacca\",\"Asia/Damascus\",\"Asia/Dhaka\",\"Asia/Dili\",\"Asia/Dubai\",\"Asia/Dushanbe\",\"Asia/Famagusta\",\"Asia/Gaza\",\"Asia/Harbin\",\"Asia/Hebron\",\"Asia/Ho_Chi_Minh\",\"Asia/Hong_Kong\",\"Asia/Hovd\",\"Asia/Irkutsk\",\"Asia/Istanbul\",\"Asia/Jakarta\",\"Asia/Jayapura\",\"Asia/Jerusalem\",\"Asia/Kabul\",\"Asia/Kamchatka\",\"Asia/Karachi\",\"Asia/Kashgar\",\"Asia/Kathmandu\",\"Asia/Katmandu\",\"Asia/Khandyga\",\"Asia/Kolkata\",\"Asia/Krasnoyarsk\",\"Asia/Kuala_Lumpur\",\"Asia/Kuching\",\"Asia/Kuwait\",\"Asia/Macao\",\"Asia/Macau\",\"Asia/Magadan\",\"Asia/Makassar\",\"Asia/Manila\",\"Asia/Muscat\",\"Asia/Nicosia\",\"Asia/Novokuznetsk\",\"Asia/Novosibirsk\",\"Asia/Omsk\",\"Asia/Oral\",\"Asia/Phnom_Penh\",\"Asia/Pontianak\",\"Asia/Pyongyang\",\"Asia/Qatar\",\"Asia/Qostanay\",\"Asia/Qyzylorda\",\"Asia/Rangoon\",\"Asia/Riyadh\",\"Asia/Saigon\",\"Asia/Sakhalin\",\"Asia/Samarkand\",\"Asia/Seoul\",\"Asia/Shanghai\",\"Asia/Singapore\",\"Asia/Srednekolymsk\",\"Asia/Taipei\",\"Asia/Tashkent\",\"Asia/Tbilisi\",\"Asia/Tehran\",\"Asia/Tel_Aviv\",\"Asia/Thimbu\",\"Asia/Thimphu\",\"Asia/Tokyo\",\"Asia/Tomsk\",\"Asia/Ujung_Pandang\",\"Asia/Ulaanbaatar\",\"Asia/Ulan_Bator\",\"Asia/Urumqi\",\"Asia/Ust-Nera\",\"Asia/Vientiane\",\"Asia/Vladivostok\",\"Asia/Yakutsk\",\"Asia/Yangon\",\"Asia/Yekaterinburg\",\"Asia/Yerevan\",\"Atlantic/Azores\",\"Atlantic/Bermuda\",\"Atlantic/Canary\",\"Atlantic/Cape_Verde\",\"Atlantic/Faeroe\",\"Atlantic/Faroe\",\"Atlantic/Jan_Mayen\",\"Atlantic/Madeira\",\"Atlantic/Reykjavik\",\"Atlantic/South_Georgia\",\"Atlantic/St_Helena\",\"Atlantic/Stanley\",\"Australia/ACT\",\"Australia/Adelaide\",\"Australia/Brisbane\",\"Australia/Broken_Hill\",\"Australia/Canberra\",\"Australia/Currie\",\"Australia/Darwin\",\"Australia/Eucla\",\"Australia/Hobart\",\"Australia/LHI\",\"Australia/Lindeman\",\"Australia/Lord_Howe\",\"Australia/Melbourne\",\"Australia/NSW\",\"Australia/North\",\"Australia/Perth\",\"Australia/Queensland\",\"Australia/South\",\"Australia/Sydney\",\"Australia/Tasmania\",\"Australia/Victoria\",\"Australia/West\",\"Australia/Yancowinna\",\"Brazil/Acre\",\"Brazil/DeNoronha\",\"Brazil/East\",\"Brazil/West\",\"CET\",\"CST6CDT\",\"Canada/Atlantic\",\"Canada/Central\",\"Canada/Eastern\",\"Canada/Mountain\",\"Canada/Newfoundland\",\"Canada/Pacific\",\"Canada/Saskatchewan\",\"Canada/Yukon\",\"Chile/Continental\",\"Chile/EasterIsland\",\"Cuba\",\"EET\",\"EST\",\"EST5EDT\",\"Egypt\",\"Eire\",\"Etc/GMT\",\"Etc/GMT+0\",\"Etc/GMT+1\",\"Etc/GMT+10\",\"Etc/GMT+11\",\"Etc/GMT+12\",\"Etc/GMT+2\",\"Etc/GMT+3\",\"Etc/GMT+4\",\"Etc/GMT+5\",\"Etc/GMT+6\",\"Etc/GMT+7\",\"Etc/GMT+8\",\"Etc/GMT+9\",\"Etc/GMT-0\",\"Etc/GMT-1\",\"Etc/GMT-10\",\"Etc/GMT-11\",\"Etc/GMT-12\",\"Etc/GMT-13\",\"Etc/GMT-14\",\"Etc/GMT-2\",\"Etc/GMT-3\",\"Etc/GMT-4\",\"Etc/GMT-5\",\"Etc/GMT-6\",\"Etc/GMT-7\",\"Etc/GMT-8\",\"Etc/GMT-9\",\"Etc/GMT0\",\"Etc/Greenwich\",\"Etc/UCT\",\"Etc/UTC\",\"Etc/Universal\",\"Etc/Zulu\",\"Europe/Amsterdam\",\"Europe/Andorra\",\"Europe/Astrakhan\",\"Europe/Athens\",\"Europe/Belfast\",\"Europe/Belgrade\",\"Europe/Berlin\",\"Europe/Bratislava\",\"Europe/Brussels\",\"Europe/Bucharest\",\"Europe/Budapest\",\"Europe/Busingen\",\"Europe/Chisinau\",\"Europe/Copenhagen\",\"Europe/Dublin\",\"Europe/Gibraltar\",\"Europe/Guernsey\",\"Europe/Helsinki\",\"Europe/Isle_of_Man\",\"Europe/Istanbul\",\"Europe/Jersey\",\"Europe/Kaliningrad\",\"Europe/Kiev\",\"Europe/Kirov\",\"Europe/Kyiv\",\"Europe/Lisbon\",\"Europe/Ljubljana\",\"Europe/London\",\"Europe/Luxembourg\",\"Europe/Madrid\",\"Europe/Malta\",\"Europe/Mariehamn\",\"Europe/Minsk\",\"Europe/Monaco\",\"Europe/Moscow\",\"Europe/Nicosia\",\"Europe/Oslo\",\"Europe/Paris\",\"Europe/Podgorica\",\"Europe/Prague\",\"Europe/Riga\",\"Europe/Rome\",\"Europe/Samara\",\"Europe/San_Marino\",\"Europe/Sarajevo\",\"Europe/Saratov\",\"Europe/Simferopol\",\"Europe/Skopje\",\"Europe/Sofia\",\"Europe/Stockholm\",\"Europe/Tallinn\",\"Europe/Tirane\",\"Europe/Tiraspol\",\"Europe/Ulyanovsk\",\"Europe/Uzhgorod\",\"Europe/Vaduz\",\"Europe/Vatican\",\"Europe/Vienna\",\"Europe/Vilnius\",\"Europe/Volgograd\",\"Europe/Warsaw\",\"Europe/Zagreb\",\"Europe/Zaporozhye\",\"Europe/Zurich\",\"Factory\",\"GB\",\"GB-Eire\",\"GMT\",\"GMT+0\",\"GMT-0\",\"GMT0\",\"Greenwich\",\"HST\",\"Hongkong\",\"Iceland\",\"Indian/Antananarivo\",\"Indian/Chagos\",\"Indian/Christmas\",\"Indian/Cocos\",\"Indian/Comoro\",\"Indian/Kerguelen\",\"Indian/Mahe\",\"Indian/Maldives\",\"Indian/Mauritius\",\"Indian/Mayotte\",\"Indian/Reunion\",\"Iran\",\"Israel\",\"Jamaica\",\"Japan\",\"Kwajalein\",\"Libya\",\"MET\",\"MST\",\"MST7MDT\",\"Mexico/BajaNorte\",\"Mexico/BajaSur\",\"Mexico/General\",\"NZ\",\"NZ-CHAT\",\"Navajo\",\"PRC\",\"PST8PDT\",\"Pacific/Apia\",\"Pacific/Auckland\",\"Pacific/Bougainville\",\"Pacific/Chatham\",\"Pacific/Chuuk\",\"Pacific/Easter\",\"Pacific/Efate\",\"Pacific/Enderbury\",\"Pacific/Fakaofo\",\"Pacific/Fiji\",\"Pacific/Funafuti\",\"Pacific/Galapagos\",\"Pacific/Gambier\",\"Pacific/Guadalcanal\",\"Pacific/Guam\",\"Pacific/Honolulu\",\"Pacific/Johnston\",\"Pacific/Kanton\",\"Pacific/Kiritimati\",\"Pacific/Kosrae\",\"Pacific/Kwajalein\",\"Pacific/Majuro\",\"Pacific/Marquesas\",\"Pacific/Midway\",\"Pacific/Nauru\",\"Pacific/Niue\",\"Pacific/Norfolk\",\"Pacific/Noumea\",\"Pacific/Pago_Pago\",\"Pacific/Palau\",\"Pacific/Pitcairn\",\"Pacific/Pohnpei\",\"Pacific/Ponape\",\"Pacific/Port_Moresby\",\"Pacific/Rarotonga\",\"Pacific/Saipan\",\"Pacific/Samoa\",\"Pacific/Tahiti\",\"Pacific/Tarawa\",\"Pacific/Tongatapu\",\"Pacific/Truk\",\"Pacific/Wake\",\"Pacific/Wallis\",\"Pacific/Yap\",\"Poland\",\"Portugal\",\"ROC\",\"ROK\",\"Singapore\",\"Turkey\",\"UCT\",\"US/Alaska\",\"US/Aleutian\",\"US/Arizona\",\"US/Central\",\"US/East-Indiana\",\"US/Eastern\",\"US/Hawaii\",\"US/Indiana-Starke\",\"US/Michigan\",\"US/Mountain\",\"US/Pacific\",\"US/Samoa\",\"UTC\",\"Universal\",\"W-SU\",\"WET\",\"Zulu\"],\"noNul\":true},\"from_date\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date\"}},\"until_date\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date\"}},\"total_groups\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"results\":{\"kind\":\"array\",\"item\":{\"kind\":\"object\",\"fields\":{\"period_start\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date\"}},\"total\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"9223372036854775807\"},\"open\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"overdue\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"first_due_at\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date-time\"}},\"last_due_at\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date-time\"}}},\"required\":[\"period_start\",\"total\",\"open\",\"overdue\",\"first_due_at\",\"last_due_at\"]},\"minItems\":0,\"maxItems\":20}},\"required\":[\"category\",\"page\",\"page_size\",\"as_of\",\"period\",\"time_zone\",\"from_date\",\"until_date\",\"total_groups\",\"results\"]},\"DeadlinePreview\":{\"kind\":\"object\",\"fields\":{\"category\":{\"kind\":\"ref\",\"name\":\"CategorySummary\"},\"page\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"50001\"},\"page_size\":{\"kind\":\"int64\",\"minimum\":\"20\",\"maximum\":\"20\"},\"as_of\":{\"kind\":\"string\",\"format\":\"date-time\"},\"shift\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":26,\"pattern\":\"^(-?[1-9][0-9]{0,8} )?([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\",\"duration\":true},\"min_remaining\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":26,\"pattern\":\"^(-?[1-9][0-9]{0,8} )?([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\",\"duration\":true}},\"total_tickets\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"results\":{\"kind\":\"array\",\"item\":{\"kind\":\"object\",\"fields\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"9223372036854775807\"},\"subject\":{\"kind\":\"string\"},\"due_at\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date-time\"}},\"adjusted_due_at\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date-time\"}},\"remaining\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":26,\"pattern\":\"^(-?[1-9][0-9]{0,8} )?([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\",\"duration\":true}}},\"required\":[\"id\",\"subject\",\"due_at\",\"adjusted_due_at\",\"remaining\"]},\"minItems\":0,\"maxItems\":20}},\"required\":[\"category\",\"page\",\"page_size\",\"as_of\",\"shift\",\"min_remaining\",\"total_tickets\",\"results\"]},\"TicketPriorityRaise\":{\"kind\":\"object\",\"fields\":{\"ids\":{\"kind\":\"array\",\"item\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"9223372036854775807\"},\"minItems\":1,\"maxItems\":40}},\"required\":[\"ids\"]},\"ServicePreview\":{\"kind\":\"object\",\"fields\":{\"category\":{\"kind\":\"ref\",\"name\":\"CategorySummary\"},\"page\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"50001\"},\"page_size\":{\"kind\":\"int64\",\"minimum\":\"20\",\"maximum\":\"20\"},\"shift\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":26,\"pattern\":\"^(-?[1-9][0-9]{0,8} )?([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\",\"duration\":true},\"min_start\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date-time\"}},\"total_tickets\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"results\":{\"kind\":\"array\",\"item\":{\"kind\":\"object\",\"fields\":{\"id\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"9223372036854775807\"},\"subject\":{\"kind\":\"string\"},\"service_on\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date\"}},\"service_at\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":15,\"format\":\"clock\",\"pattern\":\"^([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\"}},\"elapsed\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":26,\"pattern\":\"^(-?[1-9][0-9]{0,8} )?([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\",\"duration\":true}},\"due_at\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date-time\"}},\"service_start\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date-time\"}},\"adjusted_start\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date-time\"}},\"finish_at\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date-time\"}},\"deadline_slack\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":26,\"pattern\":\"^(-?[1-9][0-9]{0,8} )?([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\",\"duration\":true}}},\"required\":[\"id\",\"subject\",\"service_on\",\"service_at\",\"elapsed\",\"due_at\",\"service_start\",\"adjusted_start\",\"finish_at\",\"deadline_slack\"]},\"minItems\":0,\"maxItems\":20}},\"required\":[\"category\",\"page\",\"page_size\",\"shift\",\"min_start\",\"total_tickets\",\"results\"]},\"TicketSummary\":{\"kind\":\"object\",\"fields\":{\"category\":{\"kind\":\"ref\",\"name\":\"CategorySummary\"},\"page\":{\"kind\":\"int64\",\"minimum\":\"1\",\"maximum\":\"50001\"},\"page_size\":{\"kind\":\"int64\",\"minimum\":\"20\",\"maximum\":\"20\"},\"min_open\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"min_open_basis_points\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"10000\"},\"total_groups\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"results\":{\"kind\":\"array\",\"item\":{\"kind\":\"object\",\"fields\":{\"priority\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"}},\"priority_label\":{\"kind\":\"string\"},\"raise_to_priority\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"},\"raise_to_label\":{\"kind\":\"string\"},\"would_change\":{\"kind\":\"boolean\"},\"total\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"open\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"closed\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"9223372036854775807\"},\"open_basis_points\":{\"kind\":\"int64\",\"minimum\":\"0\",\"maximum\":\"10000\"},\"expected_cost_total\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":1,\"maxLength\":2002,\"pattern\":\"^-?(0|[1-9][0-9]*)(\\\\.[0-9]*[1-9])?$\",\"decimal\":{\"digits\":1000,\"minExponent\":-1000,\"maxExponent\":1000}}},\"effort_average\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"double\",\"minimum\":\"-1.7976931348623157e+308\",\"maximum\":\"1.7976931348623157e+308\"}},\"elapsed_total\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":26,\"pattern\":\"^(-?[1-9][0-9]{0,8} )?([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\",\"duration\":true}}},\"required\":[\"priority\",\"priority_label\",\"raise_to_priority\",\"raise_to_label\",\"would_change\",\"total\",\"open\",\"closed\",\"open_basis_points\",\"expected_cost_total\",\"effort_average\",\"elapsed_total\"]},\"minItems\":0,\"maxItems\":20}},\"required\":[\"category\",\"page\",\"page_size\",\"min_open\",\"min_open_basis_points\",\"total_groups\",\"results\"]},\"TicketDetail\":{\"kind\":\"object\",\"fields\":{\"ticket\":{\"kind\":\"ref\",\"name\":\"Ticket\"},\"category\":{\"kind\":\"ref\",\"name\":\"CategorySummary\"}},\"required\":[\"ticket\",\"category\"]},\"TicketPatch\":{\"kind\":\"object\",\"fields\":{\"subject\":{\"kind\":\"string\"},\"details\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\"}},\"closed\":{\"kind\":\"boolean\"},\"priority\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\",\"enum\":[\"1\",\"0\",\"-1\"]}},\"resolution\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\"}},\"due_at\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date-time\"}},\"reviewed\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"boolean\"}},\"service_on\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date\"}},\"service_at\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":15,\"format\":\"clock\",\"pattern\":\"^([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\"}},\"elapsed\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":26,\"pattern\":\"^(-?[1-9][0-9]{0,8} )?([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\",\"duration\":true}},\"effort\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"double\",\"minimum\":\"-1.7976931348623157e+308\",\"maximum\":\"1.7976931348623157e+308\"}},\"expected_cost\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":4,\"maxLength\":16,\"pattern\":\"^-?(0|[1-9][0-9]{0,11})\\\\.[0-9]{2}$\"}},\"external_reference\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":36,\"maxLength\":36,\"format\":\"uuid\",\"pattern\":\"^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$\"}},\"external_payload\":{\"kind\":\"json\",\"allowNull\":true},\"external_url\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\"}},\"labels\":{\"kind\":\"array\",\"item\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"}}},\"required\":[]},\"TicketUpdate\":{\"kind\":\"object\",\"fields\":{\"subject\":{\"kind\":\"string\"},\"details\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\"}},\"closed\":{\"kind\":\"boolean\"},\"priority\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\",\"enum\":[\"1\",\"0\",\"-1\"]}},\"resolution\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\"}},\"due_at\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date-time\"}},\"reviewed\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"boolean\"}},\"service_on\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"format\":\"date\"}},\"service_at\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":15,\"format\":\"clock\",\"pattern\":\"^([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\"}},\"elapsed\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":8,\"maxLength\":26,\"pattern\":\"^(-?[1-9][0-9]{0,8} )?([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\\\.[0-9]{6})?$\",\"duration\":true}},\"effort\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"double\",\"minimum\":\"-1.7976931348623157e+308\",\"maximum\":\"1.7976931348623157e+308\"}},\"expected_cost\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":4,\"maxLength\":16,\"pattern\":\"^-?(0|[1-9][0-9]{0,11})\\\\.[0-9]{2}$\"}},\"external_reference\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\",\"minLength\":36,\"maxLength\":36,\"format\":\"uuid\",\"pattern\":\"^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$\"}},\"external_payload\":{\"kind\":\"json\",\"allowNull\":true},\"external_url\":{\"kind\":\"nullable\",\"item\":{\"kind\":\"string\"}},\"labels\":{\"kind\":\"array\",\"item\":{\"kind\":\"int64\",\"minimum\":\"-9223372036854775808\",\"maximum\":\"9223372036854775807\"}}},\"required\":[\"subject\"]}}}");

export function request(operation: "helpdesk:label-list", input?: { query?: NonNullable<operations["helpdesk:label-list"]["parameters"]["query"]> }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:label-list"]["responses"]>>;
export function request(operation: "helpdesk:label-create", input: { body: NonNullable<operations["helpdesk:label-create"]["requestBody"]>["content"]["application/json"]; csrfToken: string }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:label-create"]["responses"]>>;
export function request(operation: "helpdesk:label-ensure", input: { body: NonNullable<operations["helpdesk:label-ensure"]["requestBody"]>["content"]["application/json"]; csrfToken: string }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:label-ensure"]["responses"]>>;
export function request(operation: "helpdesk:label-usage", input?: { query?: NonNullable<operations["helpdesk:label-usage"]["parameters"]["query"]> }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:label-usage"]["responses"]>>;
export function request(operation: "helpdesk:label-delete", input: { path: NonNullable<operations["helpdesk:label-delete"]["parameters"]["path"]>; csrfToken: string }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:label-delete"]["responses"]>>;
export function request(operation: "helpdesk:label-detail", input: { path: NonNullable<operations["helpdesk:label-detail"]["parameters"]["path"]> }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:label-detail"]["responses"]>>;
export function request(operation: "helpdesk:label-patch", input: { path: NonNullable<operations["helpdesk:label-patch"]["parameters"]["path"]>; body: NonNullable<operations["helpdesk:label-patch"]["requestBody"]>["content"]["application/json"]; csrfToken: string }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:label-patch"]["responses"]>>;
export function request(operation: "helpdesk:label-update", input: { path: NonNullable<operations["helpdesk:label-update"]["parameters"]["path"]>; body: NonNullable<operations["helpdesk:label-update"]["requestBody"]>["content"]["application/json"]; csrfToken: string }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:label-update"]["responses"]>>;
export function request(operation: "helpdesk:ticket-list", input?: { query?: NonNullable<operations["helpdesk:ticket-list"]["parameters"]["query"]> }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:ticket-list"]["responses"]>>;
export function request(operation: "helpdesk:ticket-create", input: { body: NonNullable<operations["helpdesk:ticket-create"]["requestBody"]>["content"]["application/json"]; csrfToken: string }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:ticket-create"]["responses"]>>;
export function request(operation: "helpdesk:ticket-bulk-update", input: { body: NonNullable<operations["helpdesk:ticket-bulk-update"]["requestBody"]>["content"]["application/json"]; csrfToken: string }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:ticket-bulk-update"]["responses"]>>;
export function request(operation: "helpdesk:ticket-bulk-create", input: { body: NonNullable<operations["helpdesk:ticket-bulk-create"]["requestBody"]>["content"]["application/json"]; csrfToken: string }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:ticket-bulk-create"]["responses"]>>;
export function request(operation: "helpdesk:deadline-calendar", input: { query: NonNullable<operations["helpdesk:deadline-calendar"]["parameters"]["query"]> }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:deadline-calendar"]["responses"]>>;
export function request(operation: "helpdesk:deadline-preview", input: { query: NonNullable<operations["helpdesk:deadline-preview"]["parameters"]["query"]> }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:deadline-preview"]["responses"]>>;
export function request(operation: "helpdesk:ticket-raise-priority", input: { body: NonNullable<operations["helpdesk:ticket-raise-priority"]["requestBody"]>["content"]["application/json"]; csrfToken: string }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:ticket-raise-priority"]["responses"]>>;
export function request(operation: "helpdesk:service-preview", input?: { query?: NonNullable<operations["helpdesk:service-preview"]["parameters"]["query"]> }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:service-preview"]["responses"]>>;
export function request(operation: "helpdesk:ticket-summary", input?: { query?: NonNullable<operations["helpdesk:ticket-summary"]["parameters"]["query"]> }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:ticket-summary"]["responses"]>>;
export function request(operation: "helpdesk:ticket-delete", input: { path: NonNullable<operations["helpdesk:ticket-delete"]["parameters"]["path"]>; csrfToken: string }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:ticket-delete"]["responses"]>>;
export function request(operation: "helpdesk:ticket-detail", input: { path: NonNullable<operations["helpdesk:ticket-detail"]["parameters"]["path"]> }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:ticket-detail"]["responses"]>>;
export function request(operation: "helpdesk:ticket-patch", input: { path: NonNullable<operations["helpdesk:ticket-patch"]["parameters"]["path"]>; body: NonNullable<operations["helpdesk:ticket-patch"]["requestBody"]>["content"]["application/json"]; csrfToken: string }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:ticket-patch"]["responses"]>>;
export function request(operation: "helpdesk:ticket-update", input: { path: NonNullable<operations["helpdesk:ticket-update"]["parameters"]["path"]>; body: NonNullable<operations["helpdesk:ticket-update"]["requestBody"]>["content"]["application/json"]; csrfToken: string }, options?: ClientOptions): Promise<ClientResponse<operations["helpdesk:ticket-update"]["responses"]>>;
export async function request(operation: string, input: OperationInput = {}, options: ClientOptions = {}) {
  return sendRequest(routes, operation, input, options);
}
