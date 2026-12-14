// SPDX-License-Identifier: Apache-2.0

// Code generated from the API's OpenAPI document by sdks/tools/generate-go.mjs. DO NOT EDIT.

package api

import "context"

// The paths a Thing's own library sends to and asks.
const PathMessages = "/v1/spaces/{key}/messages"
const PathCommands = "/v1/spaces/{key}/commands"
const PathAck = "/v1/spaces/{key}/commands/{command}/ack"

// GetV1AccountAgentspace: The Space your next agent is for
//
//	GET /v1/account/agent-space
//
// Query: signIn.
func (c *Client) GetV1AccountAgentspace(ctx context.Context, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/account/agent-space", query, nil, "", opts)
}

// PostV1AccountAgentspace: Say which Space your next agent is for
//
//	POST /v1/account/agent-space
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1AccountAgentspace(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/account/agent-space", nil, body, "", opts)
}

// GetV1AccountAgents: The agents you allowed
//
//	GET /v1/account/agents
func (c *Client) GetV1AccountAgents(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/account/agents", nil, nil, "", opts)
}

// DeleteV1AccountAgentsId: Take back what an agent was allowed
//
//	DELETE /v1/account/agents/{id}
//
// Query: dry_run.
func (c *Client) DeleteV1AccountAgentsId(ctx context.Context, id string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/account/agents/"+esc(id), query, nil, "", opts)
}

// GetV1AccountBilling: Your plan, who is billed and how
//
//	GET /v1/account/billing
func (c *Client) GetV1AccountBilling(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/account/billing", nil, nil, "", opts)
}

// PatchV1AccountBilling: Change who is billed and how
//
//	PATCH /v1/account/billing
//
// Body: JSON. Takes: If-Match.
func (c *Client) PatchV1AccountBilling(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/account/billing", nil, body, "", opts)
}

// PostV1AccountBillingCheckout: Change the plan
//
//	POST /v1/account/billing/checkout
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1AccountBillingCheckout(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/account/billing/checkout", nil, body, "", opts)
}

// GetV1AccountBillingGateways: How this country may pay
//
//	GET /v1/account/billing/gateways
//
// Query: country.
func (c *Client) GetV1AccountBillingGateways(ctx context.Context, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/account/billing/gateways", query, nil, "", opts)
}

// PostV1AccountBillingPayuInitiate: The form that opens PayU's payment page
//
//	POST /v1/account/billing/payu/initiate
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1AccountBillingPayuInitiate(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/account/billing/payu/initiate", nil, body, "", opts)
}

// GetV1AccountBillingPayuVerifyReference: Where a payment on PayU's page stands
//
//	GET /v1/account/billing/payu/verify/{reference}
func (c *Client) GetV1AccountBillingPayuVerifyReference(ctx context.Context, reference string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/account/billing/payu/verify/"+esc(reference), nil, nil, "", opts)
}

// PostV1AccountBillingSwitch: Pay another way
//
//	POST /v1/account/billing/switch
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1AccountBillingSwitch(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/account/billing/switch", nil, body, "", opts)
}

// GetV1AccountBrand: Your brand
//
//	GET /v1/account/brand
func (c *Client) GetV1AccountBrand(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/account/brand", nil, nil, "", opts)
}

// PutV1AccountBrand: Keep your brand
//
//	PUT /v1/account/brand
//
// Body: JSON.
func (c *Client) PutV1AccountBrand(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PUT", "/v1/account/brand", nil, body, "", opts)
}

// DeleteV1AccountBrand: Remove your brand
//
//	DELETE /v1/account/brand
func (c *Client) DeleteV1AccountBrand(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/account/brand", nil, nil, "", opts)
}

// GetV1AccountClasses: Your classes
//
//	GET /v1/account/classes
func (c *Client) GetV1AccountClasses(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/account/classes", nil, nil, "", opts)
}

// PostV1AccountClasses: Make a class
//
//	POST /v1/account/classes
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1AccountClasses(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/account/classes", nil, body, "", opts)
}

// GetV1AccountClassesClass: A class and every student's work
//
//	GET /v1/account/classes/{class}
func (c *Client) GetV1AccountClassesClass(ctx context.Context, class string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/account/classes/"+esc(class), nil, nil, "", opts)
}

// PatchV1AccountClassesClass: Change a class: its name, the lock, sharing
//
//	PATCH /v1/account/classes/{class}
//
// Body: JSON.
func (c *Client) PatchV1AccountClassesClass(ctx context.Context, class string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/account/classes/"+esc(class), nil, body, "", opts)
}

// PostV1AccountClassesClassCode: Make a new code for a class
//
//	POST /v1/account/classes/{class}/code
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1AccountClassesClassCode(ctx context.Context, class string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/account/classes/"+esc(class)+"/code", nil, body, "", opts)
}

// PostV1AccountClassesClassEnd: End a class
//
//	POST /v1/account/classes/{class}/end
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1AccountClassesClassEnd(ctx context.Context, class string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/account/classes/"+esc(class)+"/end", nil, body, "", opts)
}

// PostV1AccountClassesClassPeopleStudentBack: Let a student back in on another computer or phone
//
//	POST /v1/account/classes/{class}/people/{student}/back
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1AccountClassesClassPeopleStudentBack(ctx context.Context, class string, student string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/account/classes/"+esc(class)+"/people/"+esc(student)+"/back", nil, body, "", opts)
}

// PostV1AccountClassesClassSend: Send to all: the class's own Space into every student's
//
//	POST /v1/account/classes/{class}/send
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1AccountClassesClassSend(ctx context.Context, class string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/account/classes/"+esc(class)+"/send", nil, body, "", opts)
}

// GetV1AccountInvoices: Your invoices
//
//	GET /v1/account/invoices
//
// Query: limit, cursor.
func (c *Client) GetV1AccountInvoices(ctx context.Context, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/account/invoices", query, nil, "", opts)
}

// GetV1AccountInvoicesId: One invoice
//
//	GET /v1/account/invoices/{id}
func (c *Client) GetV1AccountInvoicesId(ctx context.Context, id string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/account/invoices/"+esc(id), nil, nil, "", opts)
}

// PostV1AccountInvoicesIdPay: Pay an invoice now
//
//	POST /v1/account/invoices/{id}/pay
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1AccountInvoicesIdPay(ctx context.Context, id string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/account/invoices/"+esc(id)+"/pay", nil, body, "", opts)
}

// GetV1AccountInvoicesIdPdf: One invoice, as a PDF
//
//	GET /v1/account/invoices/{id}/pdf
func (c *Client) GetV1AccountInvoicesIdPdf(ctx context.Context, id string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/account/invoices/"+esc(id)+"/pdf", nil, nil, "", opts)
}

// GetV1AccountPayments: The money that moved
//
//	GET /v1/account/payments
func (c *Client) GetV1AccountPayments(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/account/payments", nil, nil, "", opts)
}

// GetV1AccountPhone: Your phone number for text messages
//
//	GET /v1/account/phone
func (c *Client) GetV1AccountPhone(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/account/phone", nil, nil, "", opts)
}

// PostV1AccountPhone: Add or change your phone number
//
//	POST /v1/account/phone
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1AccountPhone(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/account/phone", nil, body, "", opts)
}

// DeleteV1AccountPhone: Take your phone number away
//
//	DELETE /v1/account/phone
func (c *Client) DeleteV1AccountPhone(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/account/phone", nil, nil, "", opts)
}

// PostV1AccountPhoneCheck: Type in the code that was sent to your phone
//
//	POST /v1/account/phone/check
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1AccountPhoneCheck(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/account/phone/check", nil, body, "", opts)
}

// GetV1AccountProfile: Your name and picture
//
//	GET /v1/account/profile
func (c *Client) GetV1AccountProfile(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/account/profile", nil, nil, "", opts)
}

// PatchV1AccountProfile: Change your name and picture
//
//	PATCH /v1/account/profile
//
// Body: JSON.
func (c *Client) PatchV1AccountProfile(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/account/profile", nil, body, "", opts)
}

// GetV1AccountSignin: The ways you can sign in
//
//	GET /v1/account/sign-in
func (c *Client) GetV1AccountSignin(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/account/sign-in", nil, nil, "", opts)
}

// GetV1AccountSso: Your company's sign-in
//
//	GET /v1/account/sso
func (c *Client) GetV1AccountSso(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/account/sso", nil, nil, "", opts)
}

// PostV1AccountSsoConnections: Connect an identity provider
//
//	POST /v1/account/sso/connections
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1AccountSsoConnections(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/account/sso/connections", nil, body, "", opts)
}

// PatchV1AccountSsoConnectionsId: Change a connection
//
//	PATCH /v1/account/sso/connections/{id}
//
// Body: JSON. Takes: If-Match.
func (c *Client) PatchV1AccountSsoConnectionsId(ctx context.Context, id string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/account/sso/connections/"+esc(id), nil, body, "", opts)
}

// DeleteV1AccountSsoConnectionsId: Remove a connection
//
//	DELETE /v1/account/sso/connections/{id}
//
// Query: dry_run.
func (c *Client) DeleteV1AccountSsoConnectionsId(ctx context.Context, id string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/account/sso/connections/"+esc(id), query, nil, "", opts)
}

// PostV1AccountSsoConnectionsIdScimtoken: Make a SCIM token
//
//	POST /v1/account/sso/connections/{id}/scim-token
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1AccountSsoConnectionsIdScimtoken(ctx context.Context, id string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/account/sso/connections/"+esc(id)+"/scim-token", nil, body, "", opts)
}

// DeleteV1AccountSsoConnectionsIdScimtoken: Stop the SCIM token
//
//	DELETE /v1/account/sso/connections/{id}/scim-token
//
// Query: dry_run.
func (c *Client) DeleteV1AccountSsoConnectionsIdScimtoken(ctx context.Context, id string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/account/sso/connections/"+esc(id)+"/scim-token", query, nil, "", opts)
}

// PostV1AccountSsoDomains: Add an email domain
//
//	POST /v1/account/sso/domains
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1AccountSsoDomains(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/account/sso/domains", nil, body, "", opts)
}

// PatchV1AccountSsoDomainsDomain: Make the company's sign-in the only way in for a domain, or not
//
//	PATCH /v1/account/sso/domains/{domain}
//
// Body: JSON.
func (c *Client) PatchV1AccountSsoDomainsDomain(ctx context.Context, domain string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/account/sso/domains/"+esc(domain), nil, body, "", opts)
}

// DeleteV1AccountSsoDomainsDomain: Remove a domain
//
//	DELETE /v1/account/sso/domains/{domain}
//
// Query: dry_run.
func (c *Client) DeleteV1AccountSsoDomainsDomain(ctx context.Context, domain string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/account/sso/domains/"+esc(domain), query, nil, "", opts)
}

// PostV1AccountSsoDomainsDomainCheck: Check a domain's DNS record now
//
//	POST /v1/account/sso/domains/{domain}/check
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1AccountSsoDomainsDomainCheck(ctx context.Context, domain string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/account/sso/domains/"+esc(domain)+"/check", nil, body, "", opts)
}

// GetV1AccountTerms: The terms you agreed to
//
//	GET /v1/account/terms
func (c *Client) GetV1AccountTerms(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/account/terms", nil, nil, "", opts)
}

// PostV1AccountTerms: Agree to the terms as they are now
//
//	POST /v1/account/terms
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1AccountTerms(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/account/terms", nil, body, "", opts)
}

// GetV1AccountUsage: What your account has used this month, across all its Spaces
//
//	GET /v1/account/usage
func (c *Client) GetV1AccountUsage(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/account/usage", nil, nil, "", opts)
}

// GetV1Asyncapijson: What this API streams, as an AsyncAPI 3.0 document
//
//	GET /v1/asyncapi.json
func (c *Client) GetV1Asyncapijson(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/asyncapi.json", nil, nil, "", opts)
}

// GetV1AuthMethods: The ways to sign in
//
//	GET /v1/auth/methods
func (c *Client) GetV1AuthMethods(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/auth/methods", nil, nil, "", opts)
}

// GetV1BillingPayuReturn: Back from PayU's payment page, with nothing said
//
//	GET /v1/billing/payu/return
func (c *Client) GetV1BillingPayuReturn(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/billing/payu/return", nil, nil, "", opts)
}

// PostV1BillingPayuReturn: Back from PayU's payment page
//
//	POST /v1/billing/payu/return
//
// Body: JSON, or a string as text/csv. Takes: Idempotency-Key.
func (c *Client) PostV1BillingPayuReturn(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/billing/payu/return", nil, body, "text/csv", opts)
}

// GetV1BrandsIdWhat: A brand's logo or icon
//
//	GET /v1/brands/{id}/{what}
func (c *Client) GetV1BrandsIdWhat(ctx context.Context, id string, what string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/brands/"+esc(id)+"/"+esc(what), nil, nil, "", opts)
}

// PostV1ChatPress: Take or snooze an alert from a chat (no account needed)
//
//	POST /v1/chat/press
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1ChatPress(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/chat/press", nil, body, "", opts)
}

// PostV1ClassesBack: Come back to a class on another computer or phone
//
//	POST /v1/classes/back
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1ClassesBack(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/classes/back", nil, body, "", opts)
}

// PostV1ClassesJoin: Join a class with its code
//
//	POST /v1/classes/join
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1ClassesJoin(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/classes/join", nil, body, "", opts)
}

// PostV1ClassesKeep: Take your Space of an ended class with you
//
//	POST /v1/classes/keep
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1ClassesKeep(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/classes/keep", nil, body, "", opts)
}

// PostV1ClassesLook: What class a code is for
//
//	POST /v1/classes/look
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1ClassesLook(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/classes/look", nil, body, "", opts)
}

// PostV1DocsHelped: Say whether a docs page helped (no account needed)
//
//	POST /v1/docs/helped
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1DocsHelped(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/docs/helped", nil, body, "", opts)
}

// PostV1Feedback: Tell us something
//
//	POST /v1/feedback
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1Feedback(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/feedback", nil, body, "", opts)
}

// PostV1GitsyncHookKey: A repository's hook: something was pushed
//
//	POST /v1/git-sync/hook/{key}
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1GitsyncHookKey(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/git-sync/hook/"+esc(key), nil, body, "", opts)
}

// PostV1Guests: Start with no account: a Space that lasts 24 hours
//
//	POST /v1/guests
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1Guests(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/guests", nil, body, "", opts)
}

// PostV1GuestsKeep: Keep a Space that was started with no account
//
//	POST /v1/guests/keep
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1GuestsKeep(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/guests/keep", nil, body, "", opts)
}

// PostV1InvitesAccept: Join a Space with an invitation
//
//	POST /v1/invites/accept
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1InvitesAccept(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/invites/accept", nil, body, "", opts)
}

// PostV1MailStop: Stop a kind of email (no account needed)
//
//	POST /v1/mail/stop
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1MailStop(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/mail/stop", nil, body, "", opts)
}

// GetV1Openapijson: This API, as an OpenAPI 3.1 document
//
//	GET /v1/openapi.json
func (c *Client) GetV1Openapijson(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/openapi.json", nil, nil, "", opts)
}

// PostV1PagesClaim: Claim a Thing with the code printed for it
//
//	POST /v1/pages/claim
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1PagesClaim(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/pages/claim", nil, body, "", opts)
}

// PostV1PagesForm: Send a form of a published Page
//
//	POST /v1/pages/form
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1PagesForm(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/pages/form", nil, body, "", opts)
}

// PostV1PagesMe: Who is signed in on a Space's address, and the Things they claimed
//
//	POST /v1/pages/me
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1PagesMe(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/pages/me", nil, body, "", opts)
}

// PostV1PagesOpen: Open a published Page (no account needed)
//
//	POST /v1/pages/open
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1PagesOpen(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/pages/open", nil, body, "", opts)
}

// PostV1PagesSignin: Send someone a code to sign in on a Space's address
//
//	POST /v1/pages/sign-in
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1PagesSignin(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/pages/sign-in", nil, body, "", opts)
}

// PostV1PagesSigninProviderClaim: Sign in on a Space's address with the code a provider sign-in ended with
//
//	POST /v1/pages/sign-in/provider/claim
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1PagesSigninProviderClaim(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/pages/sign-in/provider/claim", nil, body, "", opts)
}

// PostV1PagesSigninProviderFinish: The provider sent the visitor back: where they go next
//
//	POST /v1/pages/sign-in/provider/finish
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1PagesSigninProviderFinish(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/pages/sign-in/provider/finish", nil, body, "", opts)
}

// PostV1PagesSigninProviderStart: Begin signing in on a Space's address with Google or Microsoft
//
//	POST /v1/pages/sign-in/provider/start
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1PagesSigninProviderStart(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/pages/sign-in/provider/start", nil, body, "", opts)
}

// PostV1PagesSigninVerify: Sign in with the code that was emailed
//
//	POST /v1/pages/sign-in/verify
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1PagesSigninVerify(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/pages/sign-in/verify", nil, body, "", opts)
}

// PostV1PagesSigninWays: The ways a visitor may sign in on a Space's address
//
//	POST /v1/pages/sign-in/ways
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1PagesSigninWays(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/pages/sign-in/ways", nil, body, "", opts)
}

// PostV1PagesSignout: Sign out on a Space's address
//
//	POST /v1/pages/sign-out
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1PagesSignout(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/pages/sign-out", nil, body, "", opts)
}

// GetV1Resolve: Which Space a host name belongs to
//
//	GET /v1/resolve
//
// Query: host.
func (c *Client) GetV1Resolve(ctx context.Context, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/resolve", query, nil, "", opts)
}

// GetV1ScimV2ResourceTypes: SCIM: the kinds of resource
//
//	GET /v1/scim/v2/ResourceTypes
func (c *Client) GetV1ScimV2ResourceTypes(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/scim/v2/ResourceTypes", nil, nil, "", opts)
}

// GetV1ScimV2Schemas: SCIM: the schemas
//
//	GET /v1/scim/v2/Schemas
func (c *Client) GetV1ScimV2Schemas(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/scim/v2/Schemas", nil, nil, "", opts)
}

// GetV1ScimV2ServiceProviderConfig: SCIM: what this server can do
//
//	GET /v1/scim/v2/ServiceProviderConfig
func (c *Client) GetV1ScimV2ServiceProviderConfig(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/scim/v2/ServiceProviderConfig", nil, nil, "", opts)
}

// GetV1ScimV2Users: SCIM: list or find Users
//
//	GET /v1/scim/v2/Users
func (c *Client) GetV1ScimV2Users(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/scim/v2/Users", nil, nil, "", opts)
}

// PostV1ScimV2Users: SCIM: add a User
//
//	POST /v1/scim/v2/Users
//
// Body: JSON, or a string as text/csv. Takes: Idempotency-Key.
func (c *Client) PostV1ScimV2Users(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/scim/v2/Users", nil, body, "text/csv", opts)
}

// GetV1ScimV2UsersId: SCIM: read a User
//
//	GET /v1/scim/v2/Users/{id}
func (c *Client) GetV1ScimV2UsersId(ctx context.Context, id string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/scim/v2/Users/"+esc(id), nil, nil, "", opts)
}

// PutV1ScimV2UsersId: SCIM: replace a User
//
//	PUT /v1/scim/v2/Users/{id}
//
// Body: JSON, or a string as text/csv.
func (c *Client) PutV1ScimV2UsersId(ctx context.Context, id string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PUT", "/v1/scim/v2/Users/"+esc(id), nil, body, "text/csv", opts)
}

// PatchV1ScimV2UsersId: SCIM: change a User
//
//	PATCH /v1/scim/v2/Users/{id}
//
// Body: JSON, or a string as text/csv.
func (c *Client) PatchV1ScimV2UsersId(ctx context.Context, id string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/scim/v2/Users/"+esc(id), nil, body, "text/csv", opts)
}

// DeleteV1ScimV2UsersId: SCIM: remove a User
//
//	DELETE /v1/scim/v2/Users/{id}
//
// Query: dry_run.
func (c *Client) DeleteV1ScimV2UsersId(ctx context.Context, id string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/scim/v2/Users/"+esc(id), query, nil, "", opts)
}

// PostV1SharedReport: Report a Page or a shared Board (no account needed)
//
//	POST /v1/shared/report
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SharedReport(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/shared/report", nil, body, "", opts)
}

// PostV1SharedWatch: Open a shared Board (no account needed)
//
//	POST /v1/shared/watch
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SharedWatch(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/shared/watch", nil, body, "", opts)
}

// GetV1Spaces: List the account's Spaces, or the Spaces the person joined
//
//	GET /v1/spaces
//
// Query: limit, cursor, joined.
func (c *Client) GetV1Spaces(ctx context.Context, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces", query, nil, "", opts)
}

// PostV1Spaces: Create a Space
//
//	POST /v1/spaces
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1Spaces(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces", nil, body, "", opts)
}

// GetV1SpacesKey: Get a Space
//
//	GET /v1/spaces/{key}
//
// Scope: space:read.
func (c *Client) GetV1SpacesKey(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key), nil, nil, "", opts)
}

// PatchV1SpacesKey: Change a Space: its name, or the field that names its Things
//
//	PATCH /v1/spaces/{key}
//
// Scope: space:write. Body: JSON. Takes: If-Match.
func (c *Client) PatchV1SpacesKey(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key), nil, body, "", opts)
}

// GetV1SpacesKeyActivity: What happened in a Space
//
//	GET /v1/spaces/{key}/activity
//
// Scope: things:read. Query: limit, cursor, thing, kind, type, from, to.
func (c *Client) GetV1SpacesKeyActivity(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/activity", query, nil, "", opts)
}

// GetV1SpacesKeyAlerts: List alerts
//
//	GET /v1/spaces/{key}/alerts
//
// Scope: alerts:read. Query: limit, cursor, show, run.
func (c *Client) GetV1SpacesKeyAlerts(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/alerts", query, nil, "", opts)
}

// GetV1SpacesKeyAlertsAlert: Get an alert
//
//	GET /v1/spaces/{key}/alerts/{alert}
//
// Scope: alerts:read.
func (c *Client) GetV1SpacesKeyAlertsAlert(ctx context.Context, key string, alert string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/alerts/"+esc(alert), nil, nil, "", opts)
}

// PostV1SpacesKeyAlertsAlertAssign: Give an alert to a member
//
//	POST /v1/spaces/{key}/alerts/{alert}/assign
//
// Scope: alerts:write. Body: JSON. Takes: Idempotency-Key, If-Match.
func (c *Client) PostV1SpacesKeyAlertsAlertAssign(ctx context.Context, key string, alert string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/alerts/"+esc(alert)+"/assign", nil, body, "", opts)
}

// PostV1SpacesKeyAlertsAlertDone: Finish an alert
//
//	POST /v1/spaces/{key}/alerts/{alert}/done
//
// Scope: alerts:write. Body: JSON. Takes: Idempotency-Key, If-Match.
func (c *Client) PostV1SpacesKeyAlertsAlertDone(ctx context.Context, key string, alert string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/alerts/"+esc(alert)+"/done", nil, body, "", opts)
}

// PostV1SpacesKeyAlertsAlertReopen: Open an alert again
//
//	POST /v1/spaces/{key}/alerts/{alert}/reopen
//
// Scope: alerts:write. Body: JSON. Takes: Idempotency-Key, If-Match.
func (c *Client) PostV1SpacesKeyAlertsAlertReopen(ctx context.Context, key string, alert string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/alerts/"+esc(alert)+"/reopen", nil, body, "", opts)
}

// PostV1SpacesKeyAlertsAlertSnooze: Snooze an alert
//
//	POST /v1/spaces/{key}/alerts/{alert}/snooze
//
// Scope: alerts:write. Body: JSON. Takes: Idempotency-Key, If-Match.
func (c *Client) PostV1SpacesKeyAlertsAlertSnooze(ctx context.Context, key string, alert string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/alerts/"+esc(alert)+"/snooze", nil, body, "", opts)
}

// PostV1SpacesKeyAlertsAlertTake: Take an alert
//
//	POST /v1/spaces/{key}/alerts/{alert}/take
//
// Scope: alerts:write. Body: JSON. Takes: Idempotency-Key, If-Match.
func (c *Client) PostV1SpacesKeyAlertsAlertTake(ctx context.Context, key string, alert string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/alerts/"+esc(alert)+"/take", nil, body, "", opts)
}

// GetV1SpacesKeyAlertsAlertTold: Who was told of an alert
//
//	GET /v1/spaces/{key}/alerts/{alert}/told
//
// Scope: alerts:read.
func (c *Client) GetV1SpacesKeyAlertsAlertTold(ctx context.Context, key string, alert string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/alerts/"+esc(alert)+"/told", nil, nil, "", opts)
}

// GetV1SpacesKeyAudit: The audit log
//
//	GET /v1/spaces/{key}/audit
//
// Scope: audit:read. Query: limit, cursor, from, to, caller.
func (c *Client) GetV1SpacesKeyAudit(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/audit", query, nil, "", opts)
}

// PostV1SpacesKeyAuditExports: Export the audit log as a file
//
//	POST /v1/spaces/{key}/audit/exports
//
// Scope: audit:read. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyAuditExports(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/audit/exports", nil, body, "", opts)
}

// GetV1SpacesKeyBoards: List Boards
//
//	GET /v1/spaces/{key}/boards
//
// Scope: boards:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyBoards(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/boards", query, nil, "", opts)
}

// PostV1SpacesKeyBoards: Make a Board
//
//	POST /v1/spaces/{key}/boards
//
// Scope: boards:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyBoards(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/boards", nil, body, "", opts)
}

// GetV1SpacesKeyBoardsBoard: Get a Board
//
//	GET /v1/spaces/{key}/boards/{board}
//
// Scope: boards:read.
func (c *Client) GetV1SpacesKeyBoardsBoard(ctx context.Context, key string, board string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/boards/"+esc(board), nil, nil, "", opts)
}

// PatchV1SpacesKeyBoardsBoard: Rename a Board or change its blocks
//
//	PATCH /v1/spaces/{key}/boards/{board}
//
// Scope: boards:write. Body: JSON. Takes: If-Match.
func (c *Client) PatchV1SpacesKeyBoardsBoard(ctx context.Context, key string, board string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/boards/"+esc(board), nil, body, "", opts)
}

// DeleteV1SpacesKeyBoardsBoard: Delete a Board
//
//	DELETE /v1/spaces/{key}/boards/{board}
//
// Scope: boards:write. Query: dry_run. Takes: If-Match.
func (c *Client) DeleteV1SpacesKeyBoardsBoard(ctx context.Context, key string, board string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/boards/"+esc(board), query, nil, "", opts)
}

// GetV1SpacesKeyBoardsBoardShare: Whether a Board is shared, and its link
//
//	GET /v1/spaces/{key}/boards/{board}/share
//
// Scope: boards:read.
func (c *Client) GetV1SpacesKeyBoardsBoardShare(ctx context.Context, key string, board string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/boards/"+esc(board)+"/share", nil, nil, "", opts)
}

// PatchV1SpacesKeyBoardsBoardShare: Share a Board with a link, stop sharing it, or make a new link
//
//	PATCH /v1/spaces/{key}/boards/{board}/share
//
// Scope: boards:write. Body: JSON.
func (c *Client) PatchV1SpacesKeyBoardsBoardShare(ctx context.Context, key string, board string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/boards/"+esc(board)+"/share", nil, body, "", opts)
}

// GetV1SpacesKeyBoardsBoardShareVisits: Who looked at a shared Board
//
//	GET /v1/spaces/{key}/boards/{board}/share/visits
//
// Scope: boards:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyBoardsBoardShareVisits(ctx context.Context, key string, board string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/boards/"+esc(board)+"/share/visits", query, nil, "", opts)
}

// GetV1SpacesKeyBoardsBoardVersions: The history of a Board
//
//	GET /v1/spaces/{key}/boards/{board}/versions
//
// Scope: boards:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyBoardsBoardVersions(ctx context.Context, key string, board string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/boards/"+esc(board)+"/versions", query, nil, "", opts)
}

// PostV1SpacesKeyBoardsBoardVersionsNumberRestore: Go back to a version of a Board
//
//	POST /v1/spaces/{key}/boards/{board}/versions/{number}/restore
//
// Scope: boards:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyBoardsBoardVersionsNumberRestore(ctx context.Context, key string, board string, number string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/boards/"+esc(board)+"/versions/"+esc(number)+"/restore", nil, body, "", opts)
}

// GetV1SpacesKeyCalculated: List calculated Signals
//
//	GET /v1/spaces/{key}/calculated
//
// Scope: things:read. Query: thing, kind.
func (c *Client) GetV1SpacesKeyCalculated(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/calculated", query, nil, "", opts)
}

// PostV1SpacesKeyCalculated: Make a calculated Signal
//
//	POST /v1/spaces/{key}/calculated
//
// Scope: things:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyCalculated(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/calculated", nil, body, "", opts)
}

// PostV1SpacesKeyCalculatedTry: Try a formula on the last 24 hours
//
//	POST /v1/spaces/{key}/calculated/try
//
// Scope: things:read. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyCalculatedTry(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/calculated/try", nil, body, "", opts)
}

// GetV1SpacesKeyCalculatedCalculated: Get a calculated Signal
//
//	GET /v1/spaces/{key}/calculated/{calculated}
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyCalculatedCalculated(ctx context.Context, key string, calculated string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/calculated/"+esc(calculated), nil, nil, "", opts)
}

// PatchV1SpacesKeyCalculatedCalculated: Change a calculated Signal
//
//	PATCH /v1/spaces/{key}/calculated/{calculated}
//
// Scope: things:write. Body: JSON. Takes: If-Match.
func (c *Client) PatchV1SpacesKeyCalculatedCalculated(ctx context.Context, key string, calculated string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/calculated/"+esc(calculated), nil, body, "", opts)
}

// DeleteV1SpacesKeyCalculatedCalculated: Delete a calculated Signal
//
//	DELETE /v1/spaces/{key}/calculated/{calculated}
//
// Scope: things:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyCalculatedCalculated(ctx context.Context, key string, calculated string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/calculated/"+esc(calculated), query, nil, "", opts)
}

// GetV1SpacesKeyCharging: How the Space's customers are charged
//
//	GET /v1/spaces/{key}/charging
//
// Scope: customers:read.
func (c *Client) GetV1SpacesKeyCharging(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/charging", nil, nil, "", opts)
}

// PutV1SpacesKeyCharging: Set the prices customers are charged
//
//	PUT /v1/spaces/{key}/charging
//
// Scope: customers:write. Body: JSON.
func (c *Client) PutV1SpacesKeyCharging(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PUT", "/v1/spaces/"+esc(key)+"/charging", nil, body, "", opts)
}

// DeleteV1SpacesKeyChargingAccount: Let go of the payment account
//
//	DELETE /v1/spaces/{key}/charging/account
//
// Scope: customers:write.
func (c *Client) DeleteV1SpacesKeyChargingAccount(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/charging/account", nil, nil, "", opts)
}

// PostV1SpacesKeyChargingCheck: Ask the payment account whether it can charge yet
//
//	POST /v1/spaces/{key}/charging/check
//
// Scope: customers:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyChargingCheck(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/charging/check", nil, body, "", opts)
}

// PostV1SpacesKeyChargingConnect: Connect the owner's own payment account
//
//	POST /v1/spaces/{key}/charging/connect
//
// Scope: customers:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyChargingConnect(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/charging/connect", nil, body, "", opts)
}

// GetV1SpacesKeyChargingInvoices: The invoices made for the Space's customers
//
//	GET /v1/spaces/{key}/charging/invoices
//
// Scope: customers:read. Query: customer, limit.
func (c *Client) GetV1SpacesKeyChargingInvoices(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/charging/invoices", query, nil, "", opts)
}

// GetV1SpacesKeyClaimcodes: The codes printed for Things, and who claimed each
//
//	GET /v1/spaces/{key}/claim-codes
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyClaimcodes(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/claim-codes", nil, nil, "", opts)
}

// DeleteV1SpacesKeyClaimcodesCode: Delete a code
//
//	DELETE /v1/spaces/{key}/claim-codes/{code}
//
// Scope: things:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyClaimcodesCode(ctx context.Context, key string, code string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/claim-codes/"+esc(code), query, nil, "", opts)
}

// PostV1SpacesKeyClaimcodesCodeRelease: Take a claimed Thing back
//
//	POST /v1/spaces/{key}/claim-codes/{code}/release
//
// Scope: things:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyClaimcodesCodeRelease(ctx context.Context, key string, code string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/claim-codes/"+esc(code)+"/release", nil, body, "", opts)
}

// GetV1SpacesKeyCommands: List the Space's commands, or (as a Thing) take the ones that wait for it
//
//	GET /v1/spaces/{key}/commands
//
// Scope: commands:read. Query: limit, cursor, after.
func (c *Client) GetV1SpacesKeyCommands(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/commands", query, nil, "", opts)
}

// PostV1SpacesKeyCommandsCommandAck: The Thing says it did the command (by token alone)
//
//	POST /v1/spaces/{key}/commands/{command}/ack
//
// Scope: messages:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyCommandsCommandAck(ctx context.Context, key string, command string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/commands/"+esc(command)+"/ack", nil, body, "", opts)
}

// GetV1SpacesKeyCustomers: List the Space's customers
//
//	GET /v1/spaces/{key}/customers
//
// Scope: customers:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyCustomers(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/customers", query, nil, "", opts)
}

// PostV1SpacesKeyCustomers: Add a customer
//
//	POST /v1/spaces/{key}/customers
//
// Scope: customers:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyCustomers(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/customers", nil, body, "", opts)
}

// GetV1SpacesKeyCustomersCustomer: Get a customer
//
//	GET /v1/spaces/{key}/customers/{customer}
//
// Scope: customers:read.
func (c *Client) GetV1SpacesKeyCustomersCustomer(ctx context.Context, key string, customer string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/customers/"+esc(customer), nil, nil, "", opts)
}

// PatchV1SpacesKeyCustomersCustomer: Change a customer
//
//	PATCH /v1/spaces/{key}/customers/{customer}
//
// Scope: customers:write. Body: JSON. Takes: If-Match.
func (c *Client) PatchV1SpacesKeyCustomersCustomer(ctx context.Context, key string, customer string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/customers/"+esc(customer), nil, body, "", opts)
}

// DeleteV1SpacesKeyCustomersCustomer: Remove a customer
//
//	DELETE /v1/spaces/{key}/customers/{customer}
//
// Scope: customers:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyCustomersCustomer(ctx context.Context, key string, customer string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/customers/"+esc(customer), query, nil, "", opts)
}

// PutV1SpacesKeyCustomersCustomerPagesPage: Say a Page is for a customer's people alone
//
//	PUT /v1/spaces/{key}/customers/{customer}/pages/{page}
//
// Scope: customers:write. Body: JSON.
func (c *Client) PutV1SpacesKeyCustomersCustomerPagesPage(ctx context.Context, key string, customer string, page string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PUT", "/v1/spaces/"+esc(key)+"/customers/"+esc(customer)+"/pages/"+esc(page), nil, body, "", opts)
}

// DeleteV1SpacesKeyCustomersCustomerPagesPage: A Page is no longer for a customer's people alone
//
//	DELETE /v1/spaces/{key}/customers/{customer}/pages/{page}
//
// Scope: customers:write.
func (c *Client) DeleteV1SpacesKeyCustomersCustomerPagesPage(ctx context.Context, key string, customer string, page string, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/customers/"+esc(customer)+"/pages/"+esc(page), nil, nil, "", opts)
}

// PutV1SpacesKeyCustomersCustomerPeoplePerson: Say someone who signs in on the Space's Pages is one of a customer's people
//
//	PUT /v1/spaces/{key}/customers/{customer}/people/{person}
//
// Scope: customers:write. Body: JSON.
func (c *Client) PutV1SpacesKeyCustomersCustomerPeoplePerson(ctx context.Context, key string, customer string, person string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PUT", "/v1/spaces/"+esc(key)+"/customers/"+esc(customer)+"/people/"+esc(person), nil, body, "", opts)
}

// DeleteV1SpacesKeyCustomersCustomerPeoplePerson: Someone is no longer one of a customer's people
//
//	DELETE /v1/spaces/{key}/customers/{customer}/people/{person}
//
// Scope: customers:write.
func (c *Client) DeleteV1SpacesKeyCustomersCustomerPeoplePerson(ctx context.Context, key string, customer string, person string, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/customers/"+esc(customer)+"/people/"+esc(person), nil, nil, "", opts)
}

// PutV1SpacesKeyCustomersCustomerThingsThing: Say a Thing is a customer's
//
//	PUT /v1/spaces/{key}/customers/{customer}/things/{thing}
//
// Scope: customers:write. Body: JSON.
func (c *Client) PutV1SpacesKeyCustomersCustomerThingsThing(ctx context.Context, key string, customer string, thing string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PUT", "/v1/spaces/"+esc(key)+"/customers/"+esc(customer)+"/things/"+esc(thing), nil, body, "", opts)
}

// DeleteV1SpacesKeyCustomersCustomerThingsThing: A Thing is no longer a customer's
//
//	DELETE /v1/spaces/{key}/customers/{customer}/things/{thing}
//
// Scope: customers:write.
func (c *Client) DeleteV1SpacesKeyCustomersCustomerThingsThing(ctx context.Context, key string, customer string, thing string, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/customers/"+esc(customer)+"/things/"+esc(thing), nil, nil, "", opts)
}

// GetV1SpacesKeyCustomersCustomerUsage: What a customer used in a month
//
//	GET /v1/spaces/{key}/customers/{customer}/usage
//
// Scope: customers:read. Query: month.
func (c *Client) GetV1SpacesKeyCustomersCustomerUsage(ctx context.Context, key string, customer string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/customers/"+esc(customer)+"/usage", query, nil, "", opts)
}

// GetV1SpacesKeyDeleted: Deleted lately
//
//	GET /v1/spaces/{key}/deleted
//
// Scope: space:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyDeleted(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/deleted", query, nil, "", opts)
}

// DeleteV1SpacesKeyDeletedId: Remove for good now
//
//	DELETE /v1/spaces/{key}/deleted/{id}
//
// Scope: space:read. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyDeletedId(ctx context.Context, key string, id string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/deleted/"+esc(id), query, nil, "", opts)
}

// PostV1SpacesKeyDeletedIdRestore: Bring back something that was deleted
//
//	POST /v1/spaces/{key}/deleted/{id}/restore
//
// Scope: space:read. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyDeletedIdRestore(ctx context.Context, key string, id string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/deleted/"+esc(id)+"/restore", nil, body, "", opts)
}

// GetV1SpacesKeyDomains: List your domains
//
//	GET /v1/spaces/{key}/domains
//
// Scope: domains:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyDomains(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/domains", query, nil, "", opts)
}

// PostV1SpacesKeyDomains: Add your own domain
//
//	POST /v1/spaces/{key}/domains
//
// Scope: domains:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyDomains(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/domains", nil, body, "", opts)
}

// GetV1SpacesKeyDomainsId: Get a domain
//
//	GET /v1/spaces/{key}/domains/{id}
//
// Scope: domains:read.
func (c *Client) GetV1SpacesKeyDomainsId(ctx context.Context, key string, id string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/domains/"+esc(id), nil, nil, "", opts)
}

// PatchV1SpacesKeyDomainsId: Point a domain at one Page or one Board, or back at the Space
//
//	PATCH /v1/spaces/{key}/domains/{id}
//
// Scope: domains:write. Body: JSON. Takes: If-Match.
func (c *Client) PatchV1SpacesKeyDomainsId(ctx context.Context, key string, id string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/domains/"+esc(id), nil, body, "", opts)
}

// DeleteV1SpacesKeyDomainsId: Remove a domain
//
//	DELETE /v1/spaces/{key}/domains/{id}
//
// Scope: domains:write. Query: dry_run. Takes: If-Match.
func (c *Client) DeleteV1SpacesKeyDomainsId(ctx context.Context, key string, id string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/domains/"+esc(id), query, nil, "", opts)
}

// PostV1SpacesKeyDomainsIdVerify: Check a domain's DNS now
//
//	POST /v1/spaces/{key}/domains/{id}/verify
//
// Scope: domains:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyDomainsIdVerify(ctx context.Context, key string, id string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/domains/"+esc(id)+"/verify", nil, body, "", opts)
}

// GetV1SpacesKeyEndusers: The people who signed up on this Space's Pages
//
//	GET /v1/spaces/{key}/end-users
//
// Scope: members:read.
func (c *Client) GetV1SpacesKeyEndusers(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/end-users", nil, nil, "", opts)
}

// DeleteV1SpacesKeyEndusersUser: Remove one of the Space's end users
//
//	DELETE /v1/spaces/{key}/end-users/{user}
//
// Scope: members:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyEndusersUser(ctx context.Context, key string, user string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/end-users/"+esc(user), query, nil, "", opts)
}

// GetV1SpacesKeyExportschedules: List the scheduled exports
//
//	GET /v1/spaces/{key}/export-schedules
//
// Scope: secrets:read.
func (c *Client) GetV1SpacesKeyExportschedules(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/export-schedules", nil, nil, "", opts)
}

// PostV1SpacesKeyExportschedules: Schedule an export
//
//	POST /v1/spaces/{key}/export-schedules
//
// Scope: secrets:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyExportschedules(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/export-schedules", nil, body, "", opts)
}

// PutV1SpacesKeyExportschedulesSchedule: Change a scheduled export
//
//	PUT /v1/spaces/{key}/export-schedules/{schedule}
//
// Scope: secrets:write. Body: JSON.
func (c *Client) PutV1SpacesKeyExportschedulesSchedule(ctx context.Context, key string, schedule string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PUT", "/v1/spaces/"+esc(key)+"/export-schedules/"+esc(schedule), nil, body, "", opts)
}

// DeleteV1SpacesKeyExportschedulesSchedule: Remove a scheduled export
//
//	DELETE /v1/spaces/{key}/export-schedules/{schedule}
//
// Scope: secrets:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyExportschedulesSchedule(ctx context.Context, key string, schedule string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/export-schedules/"+esc(schedule), query, nil, "", opts)
}

// GetV1SpacesKeyExports: List exports
//
//	GET /v1/spaces/{key}/exports
//
// Scope: things:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyExports(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/exports", query, nil, "", opts)
}

// PostV1SpacesKeyExports: Export values as a file
//
//	POST /v1/spaces/{key}/exports
//
// Scope: things:read. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyExports(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/exports", nil, body, "", opts)
}

// GetV1SpacesKeyExportsExport: Read an export
//
//	GET /v1/spaces/{key}/exports/{export}
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyExportsExport(ctx context.Context, key string, export string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/exports/"+esc(export), nil, nil, "", opts)
}

// DeleteV1SpacesKeyExportsExport: Delete an export
//
//	DELETE /v1/spaces/{key}/exports/{export}
//
// Scope: things:read. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyExportsExport(ctx context.Context, key string, export string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/exports/"+esc(export), query, nil, "", opts)
}

// GetV1SpacesKeyExportsExportFile: Download an export's file
//
//	GET /v1/spaces/{key}/exports/{export}/file
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyExportsExportFile(ctx context.Context, key string, export string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/exports/"+esc(export)+"/file", nil, nil, "", opts)
}

// GetV1SpacesKeyFavourites: Your favourite Boards and Things here
//
//	GET /v1/spaces/{key}/favourites
//
// Scope: boards:read.
func (c *Client) GetV1SpacesKeyFavourites(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/favourites", nil, nil, "", opts)
}

// PostV1SpacesKeyFavourites: Keep a Board or a Thing as a favourite
//
//	POST /v1/spaces/{key}/favourites
//
// Scope: boards:read. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyFavourites(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/favourites", nil, body, "", opts)
}

// DeleteV1SpacesKeyFavouritesKindTarget: Let a favourite go
//
//	DELETE /v1/spaces/{key}/favourites/{kind}/{target}
//
// Scope: boards:read.
func (c *Client) DeleteV1SpacesKeyFavouritesKindTarget(ctx context.Context, key string, kind string, target string, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/favourites/"+esc(kind)+"/"+esc(target), nil, nil, "", opts)
}

// GetV1SpacesKeyFiles: List the Space's files
//
//	GET /v1/spaces/{key}/files
//
// Scope: files:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyFiles(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/files", query, nil, "", opts)
}

// PostV1SpacesKeyFiles: Keep a file
//
//	POST /v1/spaces/{key}/files
//
// Scope: files:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyFiles(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/files", nil, body, "", opts)
}

// GetV1SpacesKeyFilesFile: Get a file's name, kind and size
//
//	GET /v1/spaces/{key}/files/{file}
//
// Scope: files:read.
func (c *Client) GetV1SpacesKeyFilesFile(ctx context.Context, key string, file string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/files/"+esc(file), nil, nil, "", opts)
}

// DeleteV1SpacesKeyFilesFile: Delete a file
//
//	DELETE /v1/spaces/{key}/files/{file}
//
// Scope: files:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyFilesFile(ctx context.Context, key string, file string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/files/"+esc(file), query, nil, "", opts)
}

// GetV1SpacesKeyFilesFileContent: Get a file's bytes
//
//	GET /v1/spaces/{key}/files/{file}/content
//
// Scope: files:read.
func (c *Client) GetV1SpacesKeyFilesFileContent(ctx context.Context, key string, file string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/files/"+esc(file)+"/content", nil, nil, "", opts)
}

// GetV1SpacesKeyFirmware: List the Space's firmware
//
//	GET /v1/spaces/{key}/firmware
//
// Scope: firmware:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyFirmware(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/firmware", query, nil, "", opts)
}

// PostV1SpacesKeyFirmware: Keep a firmware
//
//	POST /v1/spaces/{key}/firmware
//
// Scope: firmware:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyFirmware(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/firmware", nil, body, "", opts)
}

// GetV1SpacesKeyFirmwarecampaigns: List the Space's firmware campaigns
//
//	GET /v1/spaces/{key}/firmware-campaigns
//
// Scope: firmware:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyFirmwarecampaigns(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/firmware-campaigns", query, nil, "", opts)
}

// PostV1SpacesKeyFirmwarecampaigns: Send a firmware to many Things, in stages
//
//	POST /v1/spaces/{key}/firmware-campaigns
//
// Scope: firmware:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyFirmwarecampaigns(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/firmware-campaigns", nil, body, "", opts)
}

// GetV1SpacesKeyFirmwarecampaignsCampaign: How a firmware campaign goes
//
//	GET /v1/spaces/{key}/firmware-campaigns/{campaign}
//
// Scope: firmware:read.
func (c *Client) GetV1SpacesKeyFirmwarecampaignsCampaign(ctx context.Context, key string, campaign string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/firmware-campaigns/"+esc(campaign), nil, nil, "", opts)
}

// PostV1SpacesKeyFirmwarecampaignsCampaignBack: Put the old firmware back
//
//	POST /v1/spaces/{key}/firmware-campaigns/{campaign}/back
//
// Scope: firmware:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyFirmwarecampaignsCampaignBack(ctx context.Context, key string, campaign string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/firmware-campaigns/"+esc(campaign)+"/back", nil, body, "", opts)
}

// PostV1SpacesKeyFirmwarecampaignsCampaignStop: Stop a firmware campaign
//
//	POST /v1/spaces/{key}/firmware-campaigns/{campaign}/stop
//
// Scope: firmware:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyFirmwarecampaignsCampaignStop(ctx context.Context, key string, campaign string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/firmware-campaigns/"+esc(campaign)+"/stop", nil, body, "", opts)
}

// GetV1SpacesKeyFirmwarecampaignsCampaignThings: The Things of a firmware campaign, and how far each is
//
//	GET /v1/spaces/{key}/firmware-campaigns/{campaign}/things
//
// Scope: firmware:read. Query: limit, cursor, state.
func (c *Client) GetV1SpacesKeyFirmwarecampaignsCampaignThings(ctx context.Context, key string, campaign string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/firmware-campaigns/"+esc(campaign)+"/things", query, nil, "", opts)
}

// GetV1SpacesKeyFirmwarekey: The Space's firmware key, its public half
//
//	GET /v1/spaces/{key}/firmware-key
//
// Scope: firmware:read.
func (c *Client) GetV1SpacesKeyFirmwarekey(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/firmware-key", nil, nil, "", opts)
}

// GetV1SpacesKeyFirmwareFirmware: Get a firmware's name, version and size
//
//	GET /v1/spaces/{key}/firmware/{firmware}
//
// Scope: firmware:read.
func (c *Client) GetV1SpacesKeyFirmwareFirmware(ctx context.Context, key string, firmware string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/firmware/"+esc(firmware), nil, nil, "", opts)
}

// DeleteV1SpacesKeyFirmwareFirmware: Delete a firmware
//
//	DELETE /v1/spaces/{key}/firmware/{firmware}
//
// Scope: firmware:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyFirmwareFirmware(ctx context.Context, key string, firmware string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/firmware/"+esc(firmware), query, nil, "", opts)
}

// GetV1SpacesKeyFirmwareFirmwareContent: Get a firmware's bytes
//
//	GET /v1/spaces/{key}/firmware/{firmware}/content
//
// Scope: firmware:read.
func (c *Client) GetV1SpacesKeyFirmwareFirmwareContent(ctx context.Context, key string, firmware string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/firmware/"+esc(firmware)+"/content", nil, nil, "", opts)
}

// PostV1SpacesKeyFirstvalues: Record how long a first connection took
//
//	POST /v1/spaces/{key}/first-values
//
// Scope: things:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyFirstvalues(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/first-values", nil, body, "", opts)
}

// GetV1SpacesKeyGitsync: The repository a Space follows
//
//	GET /v1/spaces/{key}/git-sync
//
// Scope: sync:read.
func (c *Client) GetV1SpacesKeyGitsync(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/git-sync", nil, nil, "", opts)
}

// PutV1SpacesKeyGitsync: Connect a Space to a repository
//
//	PUT /v1/spaces/{key}/git-sync
//
// Scope: sync:write. Body: JSON.
func (c *Client) PutV1SpacesKeyGitsync(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PUT", "/v1/spaces/"+esc(key)+"/git-sync", nil, body, "", opts)
}

// DeleteV1SpacesKeyGitsync: Stop following a repository
//
//	DELETE /v1/spaces/{key}/git-sync
//
// Scope: sync:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyGitsync(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/git-sync", query, nil, "", opts)
}

// PostV1SpacesKeyGitsyncHooksecret: New words for the repository's webhook
//
//	POST /v1/spaces/{key}/git-sync/hook-secret
//
// Scope: sync:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyGitsyncHooksecret(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/git-sync/hook-secret", nil, body, "", opts)
}

// PostV1SpacesKeyGitsyncNow: Look at the repository now
//
//	POST /v1/spaces/{key}/git-sync/now
//
// Scope: sync:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyGitsyncNow(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/git-sync/now", nil, body, "", opts)
}

// GetV1SpacesKeyGitsyncRuns: What became of each look at the repository
//
//	GET /v1/spaces/{key}/git-sync/runs
//
// Scope: sync:read.
func (c *Client) GetV1SpacesKeyGitsyncRuns(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/git-sync/runs", nil, nil, "", opts)
}

// GetV1SpacesKeyGroups: List groups
//
//	GET /v1/spaces/{key}/groups
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyGroups(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/groups", nil, nil, "", opts)
}

// PostV1SpacesKeyGroups: Save a group: a way to find Things
//
//	POST /v1/spaces/{key}/groups
//
// Scope: things:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyGroups(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/groups", nil, body, "", opts)
}

// GetV1SpacesKeyGroupsGroup: Get a group
//
//	GET /v1/spaces/{key}/groups/{group}
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyGroupsGroup(ctx context.Context, key string, group string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/groups/"+esc(group), nil, nil, "", opts)
}

// PatchV1SpacesKeyGroupsGroup: Change a group
//
//	PATCH /v1/spaces/{key}/groups/{group}
//
// Scope: things:write. Body: JSON. Takes: If-Match.
func (c *Client) PatchV1SpacesKeyGroupsGroup(ctx context.Context, key string, group string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/groups/"+esc(group), nil, body, "", opts)
}

// DeleteV1SpacesKeyGroupsGroup: Delete a group
//
//	DELETE /v1/spaces/{key}/groups/{group}
//
// Scope: things:write. Query: dry_run. Takes: If-Match.
func (c *Client) DeleteV1SpacesKeyGroupsGroup(ctx context.Context, key string, group string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/groups/"+esc(group), query, nil, "", opts)
}

// GetV1SpacesKeyGroupsGroupActions: What was done to a group lately, and how far each is
//
//	GET /v1/spaces/{key}/groups/{group}/actions
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyGroupsGroupActions(ctx context.Context, key string, group string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/groups/"+esc(group)+"/actions", nil, nil, "", opts)
}

// PostV1SpacesKeyGroupsGroupActions: Do something to every Thing of a group
//
//	POST /v1/spaces/{key}/groups/{group}/actions
//
// Scope: things:write. Query: dry_run. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyGroupsGroupActions(ctx context.Context, key string, group string, query Query, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/groups/"+esc(group)+"/actions", query, body, "", opts)
}

// GetV1SpacesKeyGroupsGroupActionsAction: How far something done to a group is
//
//	GET /v1/spaces/{key}/groups/{group}/actions/{action}
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyGroupsGroupActionsAction(ctx context.Context, key string, group string, action string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/groups/"+esc(group)+"/actions/"+esc(action), nil, nil, "", opts)
}

// GetV1SpacesKeyHooks: List the Space's hooks
//
//	GET /v1/spaces/{key}/hooks
//
// Scope: things:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyHooks(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/hooks", query, nil, "", opts)
}

// PostV1SpacesKeyHooks: Make a hook
//
//	POST /v1/spaces/{key}/hooks
//
// Scope: things:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyHooks(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/hooks", nil, body, "", opts)
}

// GetV1SpacesKeyHooksOut: List the hooks out
//
//	GET /v1/spaces/{key}/hooks/out
//
// Scope: rules:read.
func (c *Client) GetV1SpacesKeyHooksOut(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/hooks/out", nil, nil, "", opts)
}

// PostV1SpacesKeyHooksOut: Subscribe an address to what happens
//
//	POST /v1/spaces/{key}/hooks/out
//
// Scope: rules:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyHooksOut(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/hooks/out", nil, body, "", opts)
}

// DeleteV1SpacesKeyHooksOutId: Remove a hook out
//
//	DELETE /v1/spaces/{key}/hooks/out/{id}
//
// Scope: rules:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyHooksOutId(ctx context.Context, key string, id string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/hooks/out/"+esc(id), query, nil, "", opts)
}

// PostV1SpacesKeyHooksHook: What a service posts to a hook
//
//	POST /v1/spaces/{key}/hooks/{hook}
//
// Body: JSON, or a string as text/csv. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyHooksHook(ctx context.Context, key string, hook string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/hooks/"+esc(hook), nil, body, "text/csv", opts)
}

// PatchV1SpacesKeyHooksHook: Change a hook
//
//	PATCH /v1/spaces/{key}/hooks/{hook}
//
// Scope: things:write. Body: JSON.
func (c *Client) PatchV1SpacesKeyHooksHook(ctx context.Context, key string, hook string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/hooks/"+esc(hook), nil, body, "", opts)
}

// DeleteV1SpacesKeyHooksHook: Delete a hook
//
//	DELETE /v1/spaces/{key}/hooks/{hook}
//
// Scope: things:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyHooksHook(ctx context.Context, key string, hook string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/hooks/"+esc(hook), query, nil, "", opts)
}

// PostV1SpacesKeyHooksHookAddress: A new address for a hook
//
//	POST /v1/spaces/{key}/hooks/{hook}/address
//
// Scope: things:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyHooksHookAddress(ctx context.Context, key string, hook string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/hooks/"+esc(hook)+"/address", nil, body, "", opts)
}

// GetV1SpacesKeyIntegrations: List LoRaWAN integrations
//
//	GET /v1/spaces/{key}/integrations
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyIntegrations(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/integrations", nil, nil, "", opts)
}

// PostV1SpacesKeyIntegrations: Connect a network or a cloud
//
//	POST /v1/spaces/{key}/integrations
//
// Scope: things:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyIntegrations(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/integrations", nil, body, "", opts)
}

// GetV1SpacesKeyIntegrationsIntegration: Read a LoRaWAN integration
//
//	GET /v1/spaces/{key}/integrations/{integration}
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyIntegrationsIntegration(ctx context.Context, key string, integration string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/integrations/"+esc(integration), nil, nil, "", opts)
}

// PatchV1SpacesKeyIntegrationsIntegration: Change a LoRaWAN integration
//
//	PATCH /v1/spaces/{key}/integrations/{integration}
//
// Scope: things:write. Body: JSON.
func (c *Client) PatchV1SpacesKeyIntegrationsIntegration(ctx context.Context, key string, integration string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/integrations/"+esc(integration), nil, body, "", opts)
}

// DeleteV1SpacesKeyIntegrationsIntegration: Delete a LoRaWAN integration
//
//	DELETE /v1/spaces/{key}/integrations/{integration}
//
// Scope: things:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyIntegrationsIntegration(ctx context.Context, key string, integration string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/integrations/"+esc(integration), query, nil, "", opts)
}

// GetV1SpacesKeyIntegrationsIntegrationDevices: List the devices of an integration
//
//	GET /v1/spaces/{key}/integrations/{integration}/devices
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyIntegrationsIntegrationDevices(ctx context.Context, key string, integration string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/integrations/"+esc(integration)+"/devices", nil, nil, "", opts)
}

// PostV1SpacesKeyIntegrationsIntegrationSecret: Make a new secret for a LoRaWAN integration
//
//	POST /v1/spaces/{key}/integrations/{integration}/secret
//
// Scope: things:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyIntegrationsIntegrationSecret(ctx context.Context, key string, integration string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/integrations/"+esc(integration)+"/secret", nil, body, "", opts)
}

// PostV1SpacesKeyIntegrationsIntegrationUplink: An uplink from a network server
//
//	POST /v1/spaces/{key}/integrations/{integration}/uplink
//
// Scope: messages:write. Body: JSON, or a string as text/csv. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyIntegrationsIntegrationUplink(ctx context.Context, key string, integration string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/integrations/"+esc(integration)+"/uplink", nil, body, "text/csv", opts)
}

// GetV1SpacesKeyInvites: Invitations still waiting for someone
//
//	GET /v1/spaces/{key}/invites
//
// Scope: members:write.
func (c *Client) GetV1SpacesKeyInvites(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/invites", nil, nil, "", opts)
}

// PostV1SpacesKeyInvites: Invite someone with a link
//
//	POST /v1/spaces/{key}/invites
//
// Scope: members:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyInvites(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/invites", nil, body, "", opts)
}

// DeleteV1SpacesKeyInvitesId: Take an invitation back
//
//	DELETE /v1/spaces/{key}/invites/{id}
//
// Scope: members:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyInvitesId(ctx context.Context, key string, id string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/invites/"+esc(id), query, nil, "", opts)
}

// GetV1SpacesKeyKeys: List API keys
//
//	GET /v1/spaces/{key}/keys
//
// Scope: keys:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyKeys(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/keys", query, nil, "", opts)
}

// PostV1SpacesKeyKeys: Create an API key
//
//	POST /v1/spaces/{key}/keys
//
// Scope: keys:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyKeys(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/keys", nil, body, "", opts)
}

// PatchV1SpacesKeyKeysId: Change where an API key works from
//
//	PATCH /v1/spaces/{key}/keys/{id}
//
// Scope: keys:write. Body: JSON.
func (c *Client) PatchV1SpacesKeyKeysId(ctx context.Context, key string, id string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/keys/"+esc(id), nil, body, "", opts)
}

// DeleteV1SpacesKeyKeysId: Revoke an API key
//
//	DELETE /v1/spaces/{key}/keys/{id}
//
// Scope: keys:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyKeysId(ctx context.Context, key string, id string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/keys/"+esc(id), query, nil, "", opts)
}

// GetV1SpacesKeyKinds: List kinds
//
//	GET /v1/spaces/{key}/kinds
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyKinds(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/kinds", nil, nil, "", opts)
}

// PostV1SpacesKeyKinds: Make a kind, from a Thing or from a list of Signals
//
//	POST /v1/spaces/{key}/kinds
//
// Scope: things:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyKinds(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/kinds", nil, body, "", opts)
}

// GetV1SpacesKeyKindsKind: Get a kind
//
//	GET /v1/spaces/{key}/kinds/{kind}
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyKindsKind(ctx context.Context, key string, kind string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/kinds/"+esc(kind), nil, nil, "", opts)
}

// PatchV1SpacesKeyKindsKind: Change a kind
//
//	PATCH /v1/spaces/{key}/kinds/{kind}
//
// Scope: things:write. Body: JSON. Takes: If-Match.
func (c *Client) PatchV1SpacesKeyKindsKind(ctx context.Context, key string, kind string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/kinds/"+esc(kind), nil, body, "", opts)
}

// DeleteV1SpacesKeyKindsKind: Delete a kind
//
//	DELETE /v1/spaces/{key}/kinds/{kind}
//
// Scope: things:write. Query: dry_run. Takes: If-Match.
func (c *Client) DeleteV1SpacesKeyKindsKind(ctx context.Context, key string, kind string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/kinds/"+esc(kind), query, nil, "", opts)
}

// GetV1SpacesKeyMembers: List members
//
//	GET /v1/spaces/{key}/members
//
// Scope: members:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyMembers(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/members", query, nil, "", opts)
}

// PostV1SpacesKeyMembers: Add a member
//
//	POST /v1/spaces/{key}/members
//
// Scope: members:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyMembers(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/members", nil, body, "", opts)
}

// GetV1SpacesKeyMembersUser: Get a member
//
//	GET /v1/spaces/{key}/members/{user}
//
// Scope: members:read.
func (c *Client) GetV1SpacesKeyMembersUser(ctx context.Context, key string, user string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/members/"+esc(user), nil, nil, "", opts)
}

// PatchV1SpacesKeyMembersUser: Change a member's role
//
//	PATCH /v1/spaces/{key}/members/{user}
//
// Scope: members:write. Body: JSON. Takes: If-Match.
func (c *Client) PatchV1SpacesKeyMembersUser(ctx context.Context, key string, user string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/members/"+esc(user), nil, body, "", opts)
}

// DeleteV1SpacesKeyMembersUser: Remove a member
//
//	DELETE /v1/spaces/{key}/members/{user}
//
// Scope: members:write. Query: dry_run. Takes: If-Match.
func (c *Client) DeleteV1SpacesKeyMembersUser(ctx context.Context, key string, user string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/members/"+esc(user), query, nil, "", opts)
}

// GetV1SpacesKeyMessages: List a Space's latest messages
//
//	GET /v1/spaces/{key}/messages
//
// Scope: messages:read. Query: limit, cursor, thing.
func (c *Client) GetV1SpacesKeyMessages(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/messages", query, nil, "", opts)
}

// PostV1SpacesKeyMessages: Send a message from a Thing
//
//	POST /v1/spaces/{key}/messages
//
// Scope: messages:write. Query: thing. Body: JSON, or a string as text/csv. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyMessages(ctx context.Context, key string, query Query, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/messages", query, body, "text/csv", opts)
}

// GetV1SpacesKeyOncall: Who is on call
//
//	GET /v1/spaces/{key}/on-call
//
// Scope: members:read.
func (c *Client) GetV1SpacesKeyOncall(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/on-call", nil, nil, "", opts)
}

// PostV1SpacesKeyOncallShifts: Add a line to the on-call table
//
//	POST /v1/spaces/{key}/on-call/shifts
//
// Scope: members:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyOncallShifts(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/on-call/shifts", nil, body, "", opts)
}

// DeleteV1SpacesKeyOncallShiftsShift: Remove a line of the on-call table
//
//	DELETE /v1/spaces/{key}/on-call/shifts/{shift}
//
// Scope: members:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyOncallShiftsShift(ctx context.Context, key string, shift string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/on-call/shifts/"+esc(shift), query, nil, "", opts)
}

// PostV1SpacesKeyOncallSwaps: Put someone on call for a stretch
//
//	POST /v1/spaces/{key}/on-call/swaps
//
// Scope: members:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyOncallSwaps(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/on-call/swaps", nil, body, "", opts)
}

// DeleteV1SpacesKeyOncallSwapsSwap: Remove a swap
//
//	DELETE /v1/spaces/{key}/on-call/swaps/{swap}
//
// Scope: members:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyOncallSwapsSwap(ctx context.Context, key string, swap string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/on-call/swaps/"+esc(swap), query, nil, "", opts)
}

// PostV1SpacesKeyOtlpV1Logs: OpenTelemetry logs are not taken
//
//	POST /v1/spaces/{key}/otlp/v1/logs
//
// Scope: messages:write. Body: JSON, or a string as text/csv. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyOtlpV1Logs(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/otlp/v1/logs", nil, body, "text/csv", opts)
}

// PostV1SpacesKeyOtlpV1Metrics: OpenTelemetry metrics (OTLP over HTTP)
//
//	POST /v1/spaces/{key}/otlp/v1/metrics
//
// Scope: messages:write. Body: JSON, or a string as text/csv. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyOtlpV1Metrics(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/otlp/v1/metrics", nil, body, "text/csv", opts)
}

// PostV1SpacesKeyOtlpV1Traces: OpenTelemetry traces are not taken
//
//	POST /v1/spaces/{key}/otlp/v1/traces
//
// Scope: messages:write. Body: JSON, or a string as text/csv. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyOtlpV1Traces(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/otlp/v1/traces", nil, body, "text/csv", opts)
}

// GetV1SpacesKeyPagesignin: How visitors may sign in on this Space's Pages
//
//	GET /v1/spaces/{key}/page-sign-in
//
// Scope: pages:read.
func (c *Client) GetV1SpacesKeyPagesignin(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/page-sign-in", nil, nil, "", opts)
}

// PatchV1SpacesKeyPagesignin: Switch Google and Microsoft on or off for this Space's Pages
//
//	PATCH /v1/spaces/{key}/page-sign-in
//
// Scope: pages:write. Body: JSON.
func (c *Client) PatchV1SpacesKeyPagesignin(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/page-sign-in", nil, body, "", opts)
}

// GetV1SpacesKeyPages: List Pages
//
//	GET /v1/spaces/{key}/pages
//
// Scope: pages:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyPages(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/pages", query, nil, "", opts)
}

// PostV1SpacesKeyPages: Make a Page
//
//	POST /v1/spaces/{key}/pages
//
// Scope: pages:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyPages(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/pages", nil, body, "", opts)
}

// GetV1SpacesKeyPagesPage: Get a Page
//
//	GET /v1/spaces/{key}/pages/{page}
//
// Scope: pages:read.
func (c *Client) GetV1SpacesKeyPagesPage(ctx context.Context, key string, page string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/pages/"+esc(page), nil, nil, "", opts)
}

// PatchV1SpacesKeyPagesPage: Rename a Page, move it, or change its sections
//
//	PATCH /v1/spaces/{key}/pages/{page}
//
// Scope: pages:write. Body: JSON. Takes: If-Match.
func (c *Client) PatchV1SpacesKeyPagesPage(ctx context.Context, key string, page string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/pages/"+esc(page), nil, body, "", opts)
}

// DeleteV1SpacesKeyPagesPage: Delete a Page
//
//	DELETE /v1/spaces/{key}/pages/{page}
//
// Scope: pages:write. Query: dry_run. Takes: If-Match.
func (c *Client) DeleteV1SpacesKeyPagesPage(ctx context.Context, key string, page string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/pages/"+esc(page), query, nil, "", opts)
}

// PostV1SpacesKeyPagesPagePublish: Publish a Page, or take it down
//
//	POST /v1/spaces/{key}/pages/{page}/publish
//
// Scope: pages:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyPagesPagePublish(ctx context.Context, key string, page string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/pages/"+esc(page)+"/publish", nil, body, "", opts)
}

// GetV1SpacesKeyPagesPageVersions: The history of a Page
//
//	GET /v1/spaces/{key}/pages/{page}/versions
//
// Scope: pages:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyPagesPageVersions(ctx context.Context, key string, page string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/pages/"+esc(page)+"/versions", query, nil, "", opts)
}

// PostV1SpacesKeyPagesPageVersionsNumberRestore: Go back to a version of a Page
//
//	POST /v1/spaces/{key}/pages/{page}/versions/{number}/restore
//
// Scope: pages:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyPagesPageVersionsNumberRestore(ctx context.Context, key string, page string, number string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/pages/"+esc(page)+"/versions/"+esc(number)+"/restore", nil, body, "", opts)
}

// GetV1SpacesKeyPlaces: Find a place by its address
//
//	GET /v1/spaces/{key}/places
//
// Scope: space:read. Query: q, near, limit.
func (c *Client) GetV1SpacesKeyPlaces(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/places", query, nil, "", opts)
}

// GetV1SpacesKeyPlacesAt: The place under a point, in words
//
//	GET /v1/spaces/{key}/places/at
//
// Scope: space:read. Query: lat, lon.
func (c *Client) GetV1SpacesKeyPlacesAt(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/places/at", query, nil, "", opts)
}

// GetV1SpacesKeyPretend: The pretend Things that still send
//
//	GET /v1/spaces/{key}/pretend
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyPretend(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/pretend", nil, nil, "", opts)
}

// DeleteV1SpacesKeyPretend: Stop the pretend Things
//
//	DELETE /v1/spaces/{key}/pretend
//
// Scope: things:write.
func (c *Client) DeleteV1SpacesKeyPretend(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/pretend", nil, nil, "", opts)
}

// PostV1SpacesKeyPrometheusWrite: Prometheus remote write
//
//	POST /v1/spaces/{key}/prometheus/write
//
// Scope: messages:write. Body: JSON, or a string as text/csv. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyPrometheusWrite(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/prometheus/write", nil, body, "text/csv", opts)
}

// GetV1SpacesKeyPulls: List the Space's scheduled pulls
//
//	GET /v1/spaces/{key}/pulls
//
// Scope: things:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyPulls(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/pulls", query, nil, "", opts)
}

// PostV1SpacesKeyPulls: Make a scheduled pull
//
//	POST /v1/spaces/{key}/pulls
//
// Scope: things:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyPulls(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/pulls", nil, body, "", opts)
}

// PutV1SpacesKeyPullsPull: Change a scheduled pull
//
//	PUT /v1/spaces/{key}/pulls/{pull}
//
// Scope: things:write. Body: JSON.
func (c *Client) PutV1SpacesKeyPullsPull(ctx context.Context, key string, pull string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PUT", "/v1/spaces/"+esc(key)+"/pulls/"+esc(pull), nil, body, "", opts)
}

// DeleteV1SpacesKeyPullsPull: Delete a scheduled pull
//
//	DELETE /v1/spaces/{key}/pulls/{pull}
//
// Scope: things:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyPullsPull(ctx context.Context, key string, pull string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/pulls/"+esc(pull), query, nil, "", opts)
}

// PostV1SpacesKeyPullsPullNow: Ask now
//
//	POST /v1/spaces/{key}/pulls/{pull}/now
//
// Scope: things:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyPullsPullNow(ctx context.Context, key string, pull string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/pulls/"+esc(pull)+"/now", nil, body, "", opts)
}

// GetV1SpacesKeyQueues: The queues this Space reads
//
//	GET /v1/spaces/{key}/queues
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyQueues(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/queues", nil, nil, "", opts)
}

// PostV1SpacesKeyQueues: Read a queue
//
//	POST /v1/spaces/{key}/queues
//
// Scope: things:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyQueues(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/queues", nil, body, "", opts)
}

// PutV1SpacesKeyQueuesQueue: Change a queue
//
//	PUT /v1/spaces/{key}/queues/{queue}
//
// Scope: things:write. Body: JSON.
func (c *Client) PutV1SpacesKeyQueuesQueue(ctx context.Context, key string, queue string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PUT", "/v1/spaces/"+esc(key)+"/queues/"+esc(queue), nil, body, "", opts)
}

// DeleteV1SpacesKeyQueuesQueue: Stop reading a queue
//
//	DELETE /v1/spaces/{key}/queues/{queue}
//
// Scope: things:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyQueuesQueue(ctx context.Context, key string, queue string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/queues/"+esc(queue), query, nil, "", opts)
}

// GetV1SpacesKeyReports: List scheduled reports
//
//	GET /v1/spaces/{key}/reports
//
// Scope: boards:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyReports(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/reports", query, nil, "", opts)
}

// PostV1SpacesKeyReports: Make a scheduled report
//
//	POST /v1/spaces/{key}/reports
//
// Scope: boards:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyReports(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/reports", nil, body, "", opts)
}

// GetV1SpacesKeyReportsReport: Read a scheduled report
//
//	GET /v1/spaces/{key}/reports/{report}
//
// Scope: boards:read.
func (c *Client) GetV1SpacesKeyReportsReport(ctx context.Context, key string, report string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/reports/"+esc(report), nil, nil, "", opts)
}

// PatchV1SpacesKeyReportsReport: Change a scheduled report, or turn it off and on
//
//	PATCH /v1/spaces/{key}/reports/{report}
//
// Scope: boards:write. Body: JSON.
func (c *Client) PatchV1SpacesKeyReportsReport(ctx context.Context, key string, report string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/reports/"+esc(report), nil, body, "", opts)
}

// DeleteV1SpacesKeyReportsReport: Delete a scheduled report
//
//	DELETE /v1/spaces/{key}/reports/{report}
//
// Scope: boards:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyReportsReport(ctx context.Context, key string, report string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/reports/"+esc(report), query, nil, "", opts)
}

// PostV1SpacesKeyReportsReportRun: Send a report now
//
//	POST /v1/spaces/{key}/reports/{report}/run
//
// Scope: boards:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyReportsReportRun(ctx context.Context, key string, report string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/reports/"+esc(report)+"/run", nil, body, "", opts)
}

// GetV1SpacesKeyReportsReportRuns: List a report's runs
//
//	GET /v1/spaces/{key}/reports/{report}/runs
//
// Scope: boards:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyReportsReportRuns(ctx context.Context, key string, report string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/reports/"+esc(report)+"/runs", query, nil, "", opts)
}

// GetV1SpacesKeyReportsReportRunsRunFile: Download a run's PDF or CSV
//
//	GET /v1/spaces/{key}/reports/{report}/runs/{run}/file
//
// Scope: boards:read. Query: kind.
func (c *Client) GetV1SpacesKeyReportsReportRunsRunFile(ctx context.Context, key string, report string, run string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/reports/"+esc(report)+"/runs/"+esc(run)+"/file", query, nil, "", opts)
}

// GetV1SpacesKeyRoles: List the Space's own roles
//
//	GET /v1/spaces/{key}/roles
//
// Scope: members:read.
func (c *Client) GetV1SpacesKeyRoles(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/roles", nil, nil, "", opts)
}

// PostV1SpacesKeyRoles: Make a role of the Space's own
//
//	POST /v1/spaces/{key}/roles
//
// Scope: members:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyRoles(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/roles", nil, body, "", opts)
}

// GetV1SpacesKeyRolesRole: Get a role
//
//	GET /v1/spaces/{key}/roles/{role}
//
// Scope: members:read.
func (c *Client) GetV1SpacesKeyRolesRole(ctx context.Context, key string, role string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/roles/"+esc(role), nil, nil, "", opts)
}

// PatchV1SpacesKeyRolesRole: Change a role
//
//	PATCH /v1/spaces/{key}/roles/{role}
//
// Scope: members:write. Body: JSON. Takes: If-Match.
func (c *Client) PatchV1SpacesKeyRolesRole(ctx context.Context, key string, role string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/roles/"+esc(role), nil, body, "", opts)
}

// DeleteV1SpacesKeyRolesRole: Remove a role
//
//	DELETE /v1/spaces/{key}/roles/{role}
//
// Scope: members:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyRolesRole(ctx context.Context, key string, role string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/roles/"+esc(role), query, nil, "", opts)
}

// GetV1SpacesKeyRules: List Rules
//
//	GET /v1/spaces/{key}/rules
//
// Scope: rules:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyRules(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/rules", query, nil, "", opts)
}

// PostV1SpacesKeyRules: Create a Rule
//
//	POST /v1/spaces/{key}/rules
//
// Scope: rules:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyRules(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/rules", nil, body, "", opts)
}

// PostV1SpacesKeyRulesTry: Try a Rule on what was sent lately
//
//	POST /v1/spaces/{key}/rules/try
//
// Scope: rules:read. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyRulesTry(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/rules/try", nil, body, "", opts)
}

// GetV1SpacesKeyRulesRule: Get a Rule
//
//	GET /v1/spaces/{key}/rules/{rule}
//
// Scope: rules:read.
func (c *Client) GetV1SpacesKeyRulesRule(ctx context.Context, key string, rule string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/rules/"+esc(rule), nil, nil, "", opts)
}

// PatchV1SpacesKeyRulesRule: Change a Rule
//
//	PATCH /v1/spaces/{key}/rules/{rule}
//
// Scope: rules:write. Body: JSON. Takes: If-Match.
func (c *Client) PatchV1SpacesKeyRulesRule(ctx context.Context, key string, rule string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/rules/"+esc(rule), nil, body, "", opts)
}

// DeleteV1SpacesKeyRulesRule: Delete a Rule
//
//	DELETE /v1/spaces/{key}/rules/{rule}
//
// Scope: rules:write. Query: dry_run. Takes: If-Match.
func (c *Client) DeleteV1SpacesKeyRulesRule(ctx context.Context, key string, rule string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/rules/"+esc(rule), query, nil, "", opts)
}

// GetV1SpacesKeyRulesRuleHistory: What a Rule did lately
//
//	GET /v1/spaces/{key}/rules/{rule}/history
//
// Scope: rules:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyRulesRuleHistory(ctx context.Context, key string, rule string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/rules/"+esc(rule)+"/history", query, nil, "", opts)
}

// PostV1SpacesKeyRulesRuleRun: Run a Rule now
//
//	POST /v1/spaces/{key}/rules/{rule}/run
//
// Scope: commands:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyRulesRuleRun(ctx context.Context, key string, rule string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/rules/"+esc(rule)+"/run", nil, body, "", opts)
}

// GetV1SpacesKeyRulesRuleSecret: What a Rule's webhooks are signed with
//
//	GET /v1/spaces/{key}/rules/{rule}/secret
//
// Scope: rules:write.
func (c *Client) GetV1SpacesKeyRulesRuleSecret(ctx context.Context, key string, rule string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/rules/"+esc(rule)+"/secret", nil, nil, "", opts)
}

// GetV1SpacesKeyRulesRuleVersions: The history of a Rule
//
//	GET /v1/spaces/{key}/rules/{rule}/versions
//
// Scope: rules:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyRulesRuleVersions(ctx context.Context, key string, rule string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/rules/"+esc(rule)+"/versions", query, nil, "", opts)
}

// PostV1SpacesKeyRulesRuleVersionsNumberRestore: Go back to a version of a Rule
//
//	POST /v1/spaces/{key}/rules/{rule}/versions/{number}/restore
//
// Scope: rules:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyRulesRuleVersionsNumberRestore(ctx context.Context, key string, rule string, number string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/rules/"+esc(rule)+"/versions/"+esc(number)+"/restore", nil, body, "", opts)
}

// GetV1SpacesKeyScenes: List scenes
//
//	GET /v1/spaces/{key}/scenes
//
// Scope: rules:read.
func (c *Client) GetV1SpacesKeyScenes(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/scenes", nil, nil, "", opts)
}

// PostV1SpacesKeyScenes: Make a scene
//
//	POST /v1/spaces/{key}/scenes
//
// Scope: rules:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyScenes(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/scenes", nil, body, "", opts)
}

// PostV1SpacesKeyScenesSceneRun: Run a scene
//
//	POST /v1/spaces/{key}/scenes/{scene}/run
//
// Scope: commands:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyScenesSceneRun(ctx context.Context, key string, scene string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/scenes/"+esc(scene)+"/run", nil, body, "", opts)
}

// GetV1SpacesKeySecrets: List secrets
//
//	GET /v1/spaces/{key}/secrets
//
// Scope: secrets:read.
func (c *Client) GetV1SpacesKeySecrets(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/secrets", nil, nil, "", opts)
}

// PostV1SpacesKeySecrets: Keep a secret
//
//	POST /v1/spaces/{key}/secrets
//
// Scope: secrets:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeySecrets(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/secrets", nil, body, "", opts)
}

// GetV1SpacesKeySecretsSecret: Read a secret's name and hint
//
//	GET /v1/spaces/{key}/secrets/{secret}
//
// Scope: secrets:read.
func (c *Client) GetV1SpacesKeySecretsSecret(ctx context.Context, key string, secret string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/secrets/"+esc(secret), nil, nil, "", opts)
}

// PatchV1SpacesKeySecretsSecret: Replace a secret's value
//
//	PATCH /v1/spaces/{key}/secrets/{secret}
//
// Scope: secrets:write. Body: JSON. Takes: If-Match.
func (c *Client) PatchV1SpacesKeySecretsSecret(ctx context.Context, key string, secret string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/secrets/"+esc(secret), nil, body, "", opts)
}

// DeleteV1SpacesKeySecretsSecret: Delete a secret
//
//	DELETE /v1/spaces/{key}/secrets/{secret}
//
// Scope: secrets:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeySecretsSecret(ctx context.Context, key string, secret string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/secrets/"+esc(secret), query, nil, "", opts)
}

// GetV1SpacesKeySecretsSecretUses: When a secret was used
//
//	GET /v1/spaces/{key}/secrets/{secret}/uses
//
// Scope: secrets:read. Query: limit.
func (c *Client) GetV1SpacesKeySecretsSecretUses(ctx context.Context, key string, secret string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/secrets/"+esc(secret)+"/uses", query, nil, "", opts)
}

// GetV1SpacesKeySignals: List a Space's Signals
//
//	GET /v1/spaces/{key}/signals
//
// Scope: things:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeySignals(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/signals", query, nil, "", opts)
}

// GetV1SpacesKeySpacefiles: A Space as files
//
//	GET /v1/spaces/{key}/space-files
//
// Scope: sync:read. Query: as.
func (c *Client) GetV1SpacesKeySpacefiles(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/space-files", query, nil, "", opts)
}

// PostV1SpacesKeySpacefiles: Bring files into a Space
//
//	POST /v1/spaces/{key}/space-files
//
// Scope: sync:write. Query: dry_run. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeySpacefiles(ctx context.Context, key string, query Query, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/space-files", query, body, "", opts)
}

// PostV1SpacesKeySql: Run a read-only SQL query
//
//	POST /v1/spaces/{key}/sql
//
// Scope: sql:read. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeySql(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/sql", nil, body, "", opts)
}

// GetV1SpacesKeySqlViews: What the SQL console can read
//
//	GET /v1/spaces/{key}/sql/views
//
// Scope: sql:read.
func (c *Client) GetV1SpacesKeySqlViews(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/sql/views", nil, nil, "", opts)
}

// GetV1SpacesKeyTables: List the Space's tables
//
//	GET /v1/spaces/{key}/tables
//
// Scope: records:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyTables(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/tables", query, nil, "", opts)
}

// PostV1SpacesKeyTables: Make a table of records
//
//	POST /v1/spaces/{key}/tables
//
// Scope: records:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyTables(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/tables", nil, body, "", opts)
}

// GetV1SpacesKeyTablesTable: Get a table
//
//	GET /v1/spaces/{key}/tables/{table}
//
// Scope: records:read.
func (c *Client) GetV1SpacesKeyTablesTable(ctx context.Context, key string, table string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/tables/"+esc(table), nil, nil, "", opts)
}

// PatchV1SpacesKeyTablesTable: Rename a table or change its columns
//
//	PATCH /v1/spaces/{key}/tables/{table}
//
// Scope: records:write. Body: JSON. Takes: If-Match.
func (c *Client) PatchV1SpacesKeyTablesTable(ctx context.Context, key string, table string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/tables/"+esc(table), nil, body, "", opts)
}

// DeleteV1SpacesKeyTablesTable: Delete a table and every record in it
//
//	DELETE /v1/spaces/{key}/tables/{table}
//
// Scope: records:write. Query: dry_run. Takes: If-Match.
func (c *Client) DeleteV1SpacesKeyTablesTable(ctx context.Context, key string, table string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/tables/"+esc(table), query, nil, "", opts)
}

// GetV1SpacesKeyTablesTableRecords: List a table's records
//
//	GET /v1/spaces/{key}/tables/{table}/records
//
// Scope: records:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyTablesTableRecords(ctx context.Context, key string, table string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/tables/"+esc(table)+"/records", query, nil, "", opts)
}

// PostV1SpacesKeyTablesTableRecords: Add a record to a table
//
//	POST /v1/spaces/{key}/tables/{table}/records
//
// Scope: records:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyTablesTableRecords(ctx context.Context, key string, table string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/tables/"+esc(table)+"/records", nil, body, "", opts)
}

// GetV1SpacesKeyTablesTableRecordsRecord: Get a record
//
//	GET /v1/spaces/{key}/tables/{table}/records/{record}
//
// Scope: records:read.
func (c *Client) GetV1SpacesKeyTablesTableRecordsRecord(ctx context.Context, key string, table string, record string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/tables/"+esc(table)+"/records/"+esc(record), nil, nil, "", opts)
}

// PatchV1SpacesKeyTablesTableRecordsRecord: Change a record
//
//	PATCH /v1/spaces/{key}/tables/{table}/records/{record}
//
// Scope: records:write. Body: JSON. Takes: If-Match.
func (c *Client) PatchV1SpacesKeyTablesTableRecordsRecord(ctx context.Context, key string, table string, record string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/tables/"+esc(table)+"/records/"+esc(record), nil, body, "", opts)
}

// DeleteV1SpacesKeyTablesTableRecordsRecord: Delete a record
//
//	DELETE /v1/spaces/{key}/tables/{table}/records/{record}
//
// Scope: records:write. Query: dry_run. Takes: If-Match.
func (c *Client) DeleteV1SpacesKeyTablesTableRecordsRecord(ctx context.Context, key string, table string, record string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/tables/"+esc(table)+"/records/"+esc(record), query, nil, "", opts)
}

// PostV1SpacesKeyTelegramCode: Start finding your Telegram chat
//
//	POST /v1/spaces/{key}/telegram/code
//
// Scope: rules:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyTelegramCode(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/telegram/code", nil, body, "", opts)
}

// PostV1SpacesKeyTelegramFind: Find the Telegram chat you just wrote from
//
//	POST /v1/spaces/{key}/telegram/find
//
// Scope: rules:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyTelegramFind(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/telegram/find", nil, body, "", opts)
}

// GetV1SpacesKeyTelling: How you are told of alerts here
//
//	GET /v1/spaces/{key}/telling
//
// Scope: alerts:read.
func (c *Client) GetV1SpacesKeyTelling(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/telling", nil, nil, "", opts)
}

// PatchV1SpacesKeyTelling: Change your quiet hours, or whether alerts are emailed to you
//
//	PATCH /v1/spaces/{key}/telling
//
// Scope: alerts:read. Body: JSON.
func (c *Client) PatchV1SpacesKeyTelling(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/telling", nil, body, "", opts)
}

// PostV1SpacesKeyTellingDevices: Turn alerts on for this device
//
//	POST /v1/spaces/{key}/telling/devices
//
// Scope: alerts:read. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyTellingDevices(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/telling/devices", nil, body, "", opts)
}

// DeleteV1SpacesKeyTellingDevicesDevice: Turn alerts off for a device of yours
//
//	DELETE /v1/spaces/{key}/telling/devices/{device}
//
// Scope: alerts:read. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyTellingDevicesDevice(ctx context.Context, key string, device string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/telling/devices/"+esc(device), query, nil, "", opts)
}

// GetV1SpacesKeyTemplates: The templates this Space offered
//
//	GET /v1/spaces/{key}/templates
//
// Scope: boards:read.
func (c *Client) GetV1SpacesKeyTemplates(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/templates", nil, nil, "", opts)
}

// PostV1SpacesKeyTemplates: Offer this Space as a template
//
//	POST /v1/spaces/{key}/templates
//
// Scope: boards:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyTemplates(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/templates", nil, body, "", opts)
}

// DeleteV1SpacesKeyTemplatesOffer: Take an offered template back
//
//	DELETE /v1/spaces/{key}/templates/{offer}
//
// Scope: boards:write.
func (c *Client) DeleteV1SpacesKeyTemplatesOffer(ctx context.Context, key string, offer string, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/templates/"+esc(offer), nil, nil, "", opts)
}

// PostV1SpacesKeyTemplatesTemplateUse: Use a template
//
//	POST /v1/spaces/{key}/templates/{template}/use
//
// Scope: boards:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyTemplatesTemplateUse(ctx context.Context, key string, template string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/templates/"+esc(template)+"/use", nil, body, "", opts)
}

// GetV1SpacesKeyThingimports: The files of Things brought in lately
//
//	GET /v1/spaces/{key}/thing-imports
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyThingimports(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/thing-imports", nil, nil, "", opts)
}

// GetV1SpacesKeyThingimportsImport: How far an import is
//
//	GET /v1/spaces/{key}/thing-imports/{import}
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyThingimportsImport(ctx context.Context, key string, import_ string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/thing-imports/"+esc(import_), nil, nil, "", opts)
}

// PostV1SpacesKeyThingimportsImportTokens: Take the file of the new Things' tokens, once
//
//	POST /v1/spaces/{key}/thing-imports/{import}/tokens
//
// Scope: things:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyThingimportsImportTokens(ctx context.Context, key string, import_ string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/thing-imports/"+esc(import_)+"/tokens", nil, body, "", opts)
}

// GetV1SpacesKeyThings: List Things
//
//	GET /v1/spaces/{key}/things
//
// Scope: things:read. Query: limit, cursor, kind, tag, group, online.
func (c *Client) GetV1SpacesKeyThings(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/things", query, nil, "", opts)
}

// PostV1SpacesKeyThings: Add a Thing and get its token
//
//	POST /v1/spaces/{key}/things
//
// Scope: things:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyThings(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/things", nil, body, "", opts)
}

// PostV1SpacesKeyThingsImports: Bring in many Things from a file
//
//	POST /v1/spaces/{key}/things/imports
//
// Scope: things:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyThingsImports(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/things/imports", nil, body, "", opts)
}

// GetV1SpacesKeyThingsThing: Get a Thing
//
//	GET /v1/spaces/{key}/things/{thing}
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyThingsThing(ctx context.Context, key string, thing string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/things/"+esc(thing), nil, nil, "", opts)
}

// PatchV1SpacesKeyThingsThing: Change a Thing: its friendly name, its kind, its tags
//
//	PATCH /v1/spaces/{key}/things/{thing}
//
// Scope: things:write. Body: JSON. Takes: If-Match.
func (c *Client) PatchV1SpacesKeyThingsThing(ctx context.Context, key string, thing string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/things/"+esc(thing), nil, body, "", opts)
}

// DeleteV1SpacesKeyThingsThing: Delete a Thing
//
//	DELETE /v1/spaces/{key}/things/{thing}
//
// Scope: things:write. Query: dry_run. Takes: If-Match.
func (c *Client) DeleteV1SpacesKeyThingsThing(ctx context.Context, key string, thing string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/things/"+esc(thing), query, nil, "", opts)
}

// PostV1SpacesKeyThingsThingClaimcodes: Make a code to print on a Thing
//
//	POST /v1/spaces/{key}/things/{thing}/claim-codes
//
// Scope: things:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyThingsThingClaimcodes(ctx context.Context, key string, thing string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/things/"+esc(thing)+"/claim-codes", nil, body, "", opts)
}

// GetV1SpacesKeyThingsThingCommands: List a Thing's commands, or (as the Thing) take the ones that wait
//
//	GET /v1/spaces/{key}/things/{thing}/commands
//
// Scope: commands:read. Query: limit, cursor, after.
func (c *Client) GetV1SpacesKeyThingsThingCommands(ctx context.Context, key string, thing string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/things/"+esc(thing)+"/commands", query, nil, "", opts)
}

// PostV1SpacesKeyThingsThingCommands: Send a command to a Thing
//
//	POST /v1/spaces/{key}/things/{thing}/commands
//
// Scope: commands:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyThingsThingCommands(ctx context.Context, key string, thing string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/things/"+esc(thing)+"/commands", nil, body, "", opts)
}

// GetV1SpacesKeyThingsThingCommandsCommand: Get a command
//
//	GET /v1/spaces/{key}/things/{thing}/commands/{command}
//
// Scope: commands:read.
func (c *Client) GetV1SpacesKeyThingsThingCommandsCommand(ctx context.Context, key string, thing string, command string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/things/"+esc(thing)+"/commands/"+esc(command), nil, nil, "", opts)
}

// DeleteV1SpacesKeyThingsThingCommandsCommand: Take a command back before it is sent
//
//	DELETE /v1/spaces/{key}/things/{thing}/commands/{command}
//
// Scope: commands:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyThingsThingCommandsCommand(ctx context.Context, key string, thing string, command string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/things/"+esc(thing)+"/commands/"+esc(command), query, nil, "", opts)
}

// PostV1SpacesKeyThingsThingCommandsCommandAck: The Thing says it did the command
//
//	POST /v1/spaces/{key}/things/{thing}/commands/{command}/ack
//
// Scope: messages:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyThingsThingCommandsCommandAck(ctx context.Context, key string, thing string, command string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/things/"+esc(thing)+"/commands/"+esc(command)+"/ack", nil, body, "", opts)
}

// GetV1SpacesKeyThingsThingHealth: How a Thing is
//
//	GET /v1/spaces/{key}/things/{thing}/health
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyThingsThingHealth(ctx context.Context, key string, thing string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/things/"+esc(thing)+"/health", nil, nil, "", opts)
}

// PostV1SpacesKeyThingsThingReplace: This one broke: here is the new one
//
//	POST /v1/spaces/{key}/things/{thing}/replace
//
// Scope: things:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyThingsThingReplace(ctx context.Context, key string, thing string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/things/"+esc(thing)+"/replace", nil, body, "", opts)
}

// GetV1SpacesKeyThingsThingSignals: List a Thing's Signals with their newest values
//
//	GET /v1/spaces/{key}/things/{thing}/signals
//
// Scope: things:read. Query: limit, cursor.
func (c *Client) GetV1SpacesKeyThingsThingSignals(ctx context.Context, key string, thing string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/things/"+esc(thing)+"/signals", query, nil, "", opts)
}

// PatchV1SpacesKeyThingsThingSignalsSignal: Give a Signal a friendly name or a unit
//
//	PATCH /v1/spaces/{key}/things/{thing}/signals/{signal}
//
// Scope: things:write. Body: JSON. Takes: If-Match.
func (c *Client) PatchV1SpacesKeyThingsThingSignalsSignal(ctx context.Context, key string, thing string, signal string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/things/"+esc(thing)+"/signals/"+esc(signal), nil, body, "", opts)
}

// GetV1SpacesKeyThingsThingSignalsSignalValues: A Signal's values over time
//
//	GET /v1/spaces/{key}/things/{thing}/signals/{signal}/values
//
// Scope: things:read. Query: from, to, every, limit, cursor, tz.
func (c *Client) GetV1SpacesKeyThingsThingSignalsSignalValues(ctx context.Context, key string, thing string, signal string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/things/"+esc(thing)+"/signals/"+esc(signal)+"/values", query, nil, "", opts)
}

// PostV1SpacesKeyThingsThingToken: Give a Thing a new token
//
//	POST /v1/spaces/{key}/things/{thing}/token
//
// Scope: things:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyThingsThingToken(ctx context.Context, key string, thing string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/things/"+esc(thing)+"/token", nil, body, "", opts)
}

// GetV1SpacesKeyUsage: What the account has used this month
//
//	GET /v1/spaces/{key}/usage
//
// Scope: usage:read.
func (c *Client) GetV1SpacesKeyUsage(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/usage", nil, nil, "", opts)
}

// GetV1SpacesKeyWhatsappContacts: List WhatsApp contacts
//
//	GET /v1/spaces/{key}/whatsapp/contacts
//
// Scope: contacts:read.
func (c *Client) GetV1SpacesKeyWhatsappContacts(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/whatsapp/contacts", nil, nil, "", opts)
}

// PostV1SpacesKeyWhatsappContacts: Add a WhatsApp contact
//
//	POST /v1/spaces/{key}/whatsapp/contacts
//
// Scope: contacts:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyWhatsappContacts(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/whatsapp/contacts", nil, body, "", opts)
}

// PatchV1SpacesKeyWhatsappContactsContact: Rename a WhatsApp contact, or change its language
//
//	PATCH /v1/spaces/{key}/whatsapp/contacts/{contact}
//
// Scope: contacts:write. Body: JSON.
func (c *Client) PatchV1SpacesKeyWhatsappContactsContact(ctx context.Context, key string, contact string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/whatsapp/contacts/"+esc(contact), nil, body, "", opts)
}

// DeleteV1SpacesKeyWhatsappContactsContact: Remove a WhatsApp contact
//
//	DELETE /v1/spaces/{key}/whatsapp/contacts/{contact}
//
// Scope: contacts:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyWhatsappContactsContact(ctx context.Context, key string, contact string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/whatsapp/contacts/"+esc(contact), query, nil, "", opts)
}

// PostV1SpacesKeyWhatsappContactsContactCode: Make a new join code for a contact
//
//	POST /v1/spaces/{key}/whatsapp/contacts/{contact}/code
//
// Scope: contacts:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyWhatsappContactsContactCode(ctx context.Context, key string, contact string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/whatsapp/contacts/"+esc(contact)+"/code", nil, body, "", opts)
}

// GetV1SpacesKeyWhatsappNumbers: The WhatsApp numbers alerts can come from
//
//	GET /v1/spaces/{key}/whatsapp/numbers
//
// Scope: contacts:read.
func (c *Client) GetV1SpacesKeyWhatsappNumbers(ctx context.Context, key string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/whatsapp/numbers", nil, nil, "", opts)
}

// PostV1SpacesKeyWhatsappNumbers: Connect the Space's own WhatsApp number
//
//	POST /v1/spaces/{key}/whatsapp/numbers
//
// Scope: secrets:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyWhatsappNumbers(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/whatsapp/numbers", nil, body, "", opts)
}

// DeleteV1SpacesKeyWhatsappNumbersNumber: Disconnect one of the Space's own WhatsApp numbers
//
//	DELETE /v1/spaces/{key}/whatsapp/numbers/{number}
//
// Scope: secrets:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyWhatsappNumbersNumber(ctx context.Context, key string, number string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/whatsapp/numbers/"+esc(number), query, nil, "", opts)
}

// GetV1SpacesKeyZones: List zones
//
//	GET /v1/spaces/{key}/zones
//
// Scope: things:read. Query: things.
func (c *Client) GetV1SpacesKeyZones(ctx context.Context, key string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/zones", query, nil, "", opts)
}

// PostV1SpacesKeyZones: Make a zone
//
//	POST /v1/spaces/{key}/zones
//
// Scope: boards:write. Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1SpacesKeyZones(ctx context.Context, key string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/spaces/"+esc(key)+"/zones", nil, body, "", opts)
}

// GetV1SpacesKeyZonesZone: Read a zone
//
//	GET /v1/spaces/{key}/zones/{zone}
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyZonesZone(ctx context.Context, key string, zone string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/zones/"+esc(zone), nil, nil, "", opts)
}

// PatchV1SpacesKeyZonesZone: Change a zone
//
//	PATCH /v1/spaces/{key}/zones/{zone}
//
// Scope: boards:write. Body: JSON. Takes: If-Match.
func (c *Client) PatchV1SpacesKeyZonesZone(ctx context.Context, key string, zone string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "PATCH", "/v1/spaces/"+esc(key)+"/zones/"+esc(zone), nil, body, "", opts)
}

// DeleteV1SpacesKeyZonesZone: Delete a zone
//
//	DELETE /v1/spaces/{key}/zones/{zone}
//
// Scope: boards:write. Query: dry_run.
func (c *Client) DeleteV1SpacesKeyZonesZone(ctx context.Context, key string, zone string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "DELETE", "/v1/spaces/"+esc(key)+"/zones/"+esc(zone), query, nil, "", opts)
}

// GetV1SpacesKeyZonesZoneEvents: List who went in and out of a zone
//
//	GET /v1/spaces/{key}/zones/{zone}/events
//
// Scope: things:read. Query: limit, thing.
func (c *Client) GetV1SpacesKeyZonesZoneEvents(ctx context.Context, key string, zone string, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/zones/"+esc(zone)+"/events", query, nil, "", opts)
}

// GetV1SpacesKeyZonesZoneThings: List the Things in a zone
//
//	GET /v1/spaces/{key}/zones/{zone}/things
//
// Scope: things:read.
func (c *Client) GetV1SpacesKeyZonesZoneThings(ctx context.Context, key string, zone string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/spaces/"+esc(key)+"/zones/"+esc(zone)+"/things", nil, nil, "", opts)
}

// GetV1StaffAccountsAccount: One account: its plan, usage, Spaces, changed limits and what staff did
//
//	GET /v1/staff/accounts/{account}
func (c *Client) GetV1StaffAccountsAccount(ctx context.Context, account string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/staff/accounts/"+esc(account), nil, nil, "", opts)
}

// PostV1StaffAccountsAccountClassroom: Give an account the Classroom plan until a day
//
//	POST /v1/staff/accounts/{account}/classroom
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1StaffAccountsAccountClassroom(ctx context.Context, account string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/staff/accounts/"+esc(account)+"/classroom", nil, body, "", opts)
}

// PostV1StaffAccountsAccountOverrides: Raise or lower one account's limit for a time
//
//	POST /v1/staff/accounts/{account}/overrides
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1StaffAccountsAccountOverrides(ctx context.Context, account string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/staff/accounts/"+esc(account)+"/overrides", nil, body, "", opts)
}

// PostV1StaffAccountsAccountPause: Pause an account
//
//	POST /v1/staff/accounts/{account}/pause
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1StaffAccountsAccountPause(ctx context.Context, account string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/staff/accounts/"+esc(account)+"/pause", nil, body, "", opts)
}

// PostV1StaffAccountsAccountUnpause: Set a paused account going again
//
//	POST /v1/staff/accounts/{account}/unpause
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1StaffAccountsAccountUnpause(ctx context.Context, account string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/staff/accounts/"+esc(account)+"/unpause", nil, body, "", opts)
}

// GetV1StaffActions: What staff did lately
//
//	GET /v1/staff/actions
//
// Query: limit.
func (c *Client) GetV1StaffActions(ctx context.Context, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/staff/actions", query, nil, "", opts)
}

// GetV1StaffDocs: Which docs pages helped
//
//	GET /v1/staff/docs
func (c *Client) GetV1StaffDocs(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/staff/docs", nil, nil, "", opts)
}

// GetV1StaffFeedback: What people told us
//
//	GET /v1/staff/feedback
func (c *Client) GetV1StaffFeedback(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/staff/feedback", nil, nil, "", opts)
}

// PostV1StaffFeedbackFeedbackAnswer: Answer what someone told us
//
//	POST /v1/staff/feedback/{feedback}/answer
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1StaffFeedbackFeedbackAnswer(ctx context.Context, feedback string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/staff/feedback/"+esc(feedback)+"/answer", nil, body, "", opts)
}

// GetV1StaffFeedbackFeedbackShot: The screenshot someone sent with what they told us
//
//	GET /v1/staff/feedback/{feedback}/shot
func (c *Client) GetV1StaffFeedbackFeedbackShot(ctx context.Context, feedback string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/staff/feedback/"+esc(feedback)+"/shot", nil, nil, "", opts)
}

// GetV1StaffFind: Find an account or a Space
//
//	GET /v1/staff/find
//
// Query: q.
func (c *Client) GetV1StaffFind(ctx context.Context, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/staff/find", query, nil, "", opts)
}

// GetV1StaffFunnel: The first hour, for everyone
//
//	GET /v1/staff/funnel
//
// Query: days.
func (c *Client) GetV1StaffFunnel(ctx context.Context, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/staff/funnel", query, nil, "", opts)
}

// GetV1StaffMe: What you may do as staff
//
//	GET /v1/staff/me
func (c *Client) GetV1StaffMe(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/staff/me", nil, nil, "", opts)
}

// GetV1StaffMisuse: What there is to look at: signs, hidden Pages and Boards, paused accounts, reports
//
//	GET /v1/staff/misuse
func (c *Client) GetV1StaffMisuse(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/staff/misuse", nil, nil, "", opts)
}

// PostV1StaffOverridesOverrideEnd: End a changed limit now
//
//	POST /v1/staff/overrides/{override}/end
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1StaffOverridesOverrideEnd(ctx context.Context, override string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/staff/overrides/"+esc(override)+"/end", nil, body, "", opts)
}

// GetV1StaffPeople: Who is staff
//
//	GET /v1/staff/people
func (c *Client) GetV1StaffPeople(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/staff/people", nil, nil, "", opts)
}

// PostV1StaffPeople: Add a staff member, change what one may do, or remove one
//
//	POST /v1/staff/people
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1StaffPeople(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/staff/people", nil, body, "", opts)
}

// PostV1StaffPlanchangesChangeCancel: Take back a planned change to a plan
//
//	POST /v1/staff/plan-changes/{change}/cancel
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1StaffPlanchangesChangeCancel(ctx context.Context, change string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/staff/plan-changes/"+esc(change)+"/cancel", nil, body, "", opts)
}

// GetV1StaffPlans: The plans as they are, and the changes planned for them
//
//	GET /v1/staff/plans
func (c *Client) GetV1StaffPlans(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/staff/plans", nil, nil, "", opts)
}

// PostV1StaffPlansPlanChanges: Change what a plan allows, from a time on
//
//	POST /v1/staff/plans/{plan}/changes
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1StaffPlansPlanChanges(ctx context.Context, plan string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/staff/plans/"+esc(plan)+"/changes", nil, body, "", opts)
}

// PostV1StaffPlansPlanPreview: Before changing a plan: who would be above the new limits
//
//	POST /v1/staff/plans/{plan}/preview
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1StaffPlansPlanPreview(ctx context.Context, plan string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/staff/plans/"+esc(plan)+"/preview", nil, body, "", opts)
}

// GetV1StaffPulse: How the whole place is doing
//
//	GET /v1/staff/pulse
func (c *Client) GetV1StaffPulse(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/staff/pulse", nil, nil, "", opts)
}

// PostV1StaffSpacesSpaceHide: Hide a Page or a shared Board while it is checked
//
//	POST /v1/staff/spaces/{space}/hide
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1StaffSpacesSpaceHide(ctx context.Context, space string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/staff/spaces/"+esc(space)+"/hide", nil, body, "", opts)
}

// PostV1StaffSpacesSpaceLook: Look inside a Space, with a reason
//
//	POST /v1/staff/spaces/{space}/look
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1StaffSpacesSpaceLook(ctx context.Context, space string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/staff/spaces/"+esc(space)+"/look", nil, body, "", opts)
}

// PostV1StaffSpacesSpaceShowagain: Show a hidden Page or Board again
//
//	POST /v1/staff/spaces/{space}/show-again
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1StaffSpacesSpaceShowagain(ctx context.Context, space string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/staff/spaces/"+esc(space)+"/show-again", nil, body, "", opts)
}

// PostV1StaffSpacesSpaceTakename: Take back a claimed name
//
//	POST /v1/staff/spaces/{space}/take-name
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1StaffSpacesSpaceTakename(ctx context.Context, space string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/staff/spaces/"+esc(space)+"/take-name", nil, body, "", opts)
}

// PostV1StaffStatusNote: Write a note on the status page
//
//	POST /v1/staff/status/note
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1StaffStatusNote(ctx context.Context, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/staff/status/note", nil, body, "", opts)
}

// GetV1StaffTemplates: The templates people offered
//
//	GET /v1/staff/templates
//
// Query: state.
func (c *Client) GetV1StaffTemplates(ctx context.Context, query Query, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/staff/templates", query, nil, "", opts)
}

// PostV1StaffTemplatesOfferReview: List an offered template, or say why not
//
//	POST /v1/staff/templates/{offer}/review
//
// Body: JSON. Takes: Idempotency-Key.
func (c *Client) PostV1StaffTemplatesOfferReview(ctx context.Context, offer string, body any, opts ...Option) (any, error) {
	return c.call(ctx, "POST", "/v1/staff/templates/"+esc(offer)+"/review", nil, body, "", opts)
}

// GetV1Templates: The template gallery
//
//	GET /v1/templates
func (c *Client) GetV1Templates(ctx context.Context, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/templates", nil, nil, "", opts)
}

// GetV1TemplatesTemplate: One template
//
//	GET /v1/templates/{template}
func (c *Client) GetV1TemplatesTemplate(ctx context.Context, template string, opts ...Option) (any, error) {
	return c.call(ctx, "GET", "/v1/templates/"+esc(template), nil, nil, "", opts)
}
