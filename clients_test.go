package uaa_test

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"

	uaa "github.com/cloudfoundry-community/go-uaa"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/ghttp"
	"github.com/sclevine/spec"
)

func TestClientResourceIDsDecode(t *testing.T) {
	for _, test := range []struct {
		name    string
		payload string
		want    []string
		invalid bool
	}{
		{name: "omitted", payload: `{"client_id":"example"}`, want: []string{"stored"}},
		{name: "null", payload: `{"resource_ids":null}`},
		{name: "empty array", payload: `{"resource_ids":[]}`, want: []string{}},
		{name: "legacy string wins", payload: `{"resource_ids":["first"],"resource_ids":"last"}`, want: []string{"last"}},
		{name: "array wins", payload: `{"resource_ids":"first","resource_ids":["last"]}`, want: []string{"last"}},
		{name: "invalid final scalar", payload: `{"resource_ids":["first"],"resource_ids":true}`, invalid: true},
		{name: "invalid array member", payload: `{"resource_ids":["first",7]}`, invalid: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			g := NewWithT(t)
			client := uaa.Client{ResourceIDs: []string{"stored"}}
			err := json.Unmarshal([]byte(test.payload), &client)
			if test.invalid {
				g.Expect(err).To(HaveOccurred())
				return
			}
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(client.ResourceIDs).To(Equal(test.want))
		})
	}
}

const clientResponse string = `{
	"scope" : [ "clients.read", "clients.write" ],
	"client_id" : "00000000-0000-0000-0000-000000000001",
	"resource_ids" : [ "none" ],
	"authorized_grant_types" : [ "client_credentials" ],
	"redirect_uri" : [ "http://ant.path.wildcard/**/passback/*", "http://test1.com" ],
	"autoapprove" : [ "true" ],
	"authorities" : [ "clients.read", "clients.write" ],
	"token_salt" : "1SztLL",
	"allowedproviders" : [ "uaa", "ldap", "my-saml-provider" ],
	"name" : "My Client Name",
	"lastModified" : 1502816030525,
	"required_user_groups" : [ ]
}`

const clientListResponse = `{
	"resources" : [ {
	"client_id" : "00000000-0000-0000-0000-000000000001"
	},
	{
	"client_id" : "00000000-0000-0000-0000-000000000002"
	}],
	"startIndex" : 1,
	"itemsPerPage" : 2,
	"totalResults" : 6,
	"schemas" : [ "http://cloudfoundry.org/schema/scim/oauth-clients-1.0" ]
}`

var testClientValue uaa.Client = uaa.Client{
	ClientID:     "00000000-0000-0000-0000-000000000001",
	ClientSecret: "new_secret",
	AllowPublic:  true,
}

const testClientJSON string = `{"client_id": "00000000-0000-0000-0000-000000000001", "client_secret": "new_secret", "allowpublic": true}`

func testClientExtra(t *testing.T, when spec.G, it spec.S) {
	it.Before(func() {
		RegisterTestingT(t)
	})

	when("GetClient()", func() {
		var (
			server *ghttp.Server
			a      *uaa.API
		)

		it.Before(func() {
			server = ghttp.NewServer()
			var err error
			a, err = uaa.New(server.URL(), uaa.WithNoAuthentication())
			Expect(err).NotTo(HaveOccurred())
		})

		it.After(func() {
			if server != nil {
				server.Close()
			}
		})

		when("the client returned from the server contains an autoapprove value that is a boolean", func() {
			response := `{
      	"scope" : [ "clients.read", "clients.write" ],
      	"client_id" : "00000000-0000-0000-0000-000000000001",
      	"resource_ids" : [ "none" ],
      	"authorized_grant_types" : [ "client_credentials" ],
      	"redirect_uri" : [ "http://ant.path.wildcard/**/passback/*", "http://test1.com" ],
      	"autoapprove" : true,
      	"authorities" : [ "clients.read", "clients.write" ],
      	"token_salt" : "1SztLL",
      	"allowedproviders" : [ "uaa", "ldap", "my-saml-provider" ],
      	"name" : "My Client Name",
      	"lastModified" : 1502816030525,
      	"required_user_groups" : [ ]
      }`

			it.Before(func() {
				server.AppendHandlers(ghttp.CombineHandlers(
					ghttp.VerifyRequest("GET", uaa.ClientsEndpoint+"/00000000-0000-0000-0000-000000000001"),
					ghttp.VerifyHeaderKV("Accept", "application/json"),
					ghttp.RespondWith(http.StatusOK, response),
				))
			})

			it("decodes the autoapprove value", func() {
				client, err := a.GetClient("00000000-0000-0000-0000-000000000001")
				Expect(err).NotTo(HaveOccurred())
				Expect(client.AutoApprove()).To(Equal([]string{"true"}))
			})
		})

		when("the client returned from the server contains an autoapprove value that is a JSON array", func() {
			it.Before(func() {
				server.AppendHandlers(ghttp.CombineHandlers(
					ghttp.VerifyRequest("GET", uaa.ClientsEndpoint+"/00000000-0000-0000-0000-000000000001"),
					ghttp.VerifyHeaderKV("Accept", "application/json"),
					ghttp.RespondWith(http.StatusOK, clientResponse),
				))
			})

			it("decodes the autoapprove value", func() {
				client, err := a.GetClient("00000000-0000-0000-0000-000000000001")
				Expect(err).NotTo(HaveOccurred())
				Expect(client.AutoApprove()).To(Equal([]string{"true"}))
			})

			it("decodes the allowedproviders value", func() {
				client, err := a.GetClient("00000000-0000-0000-0000-000000000001")
				Expect(err).NotTo(HaveOccurred())
				Expect(client.AllowedProviders).To(Equal([]string{"uaa", "ldap", "my-saml-provider"}))
			})
		})

		when("the client returned from the server contains an autoapprove value that is a string", func() {
			response := `{
      	"scope" : [ "clients.read", "clients.write" ],
      	"client_id" : "00000000-0000-0000-0000-000000000001",
      	"resource_ids" : [ "none" ],
      	"authorized_grant_types" : [ "client_credentials" ],
      	"redirect_uri" : [ "http://ant.path.wildcard/**/passback/*", "http://test1.com" ],
      	"autoapprove" : "scope",
      	"authorities" : [ "clients.read", "clients.write" ],
      	"token_salt" : "1SztLL",
      	"allowedproviders" : [ "uaa", "ldap", "my-saml-provider" ],
      	"name" : "My Client Name",
      	"lastModified" : 1502816030525,
      	"required_user_groups" : [ ],
		"allowpublic" : true
      }`

			it.Before(func() {
				server.AppendHandlers(ghttp.CombineHandlers(
					ghttp.VerifyRequest("GET", uaa.ClientsEndpoint+"/00000000-0000-0000-0000-000000000001"),
					ghttp.VerifyHeaderKV("Accept", "application/json"),
					ghttp.RespondWith(http.StatusOK, response),
				))
			})

			it("decodes the autoapprove value", func() {
				client, err := a.GetClient("00000000-0000-0000-0000-000000000001")
				Expect(err).NotTo(HaveOccurred())
				Expect(client.AutoApprove()).To(Equal([]string{"scope"}))
			})

			it("decodes the allowpublic value", func() {
				client, err := a.GetClient("00000000-0000-0000-0000-000000000001")
				Expect(err).NotTo(HaveOccurred())
				Expect(client.AllowPublic).To(BeTrue())
			})
		})

		when("the client returned from the server contains an allowpublic value that is a string", func() {
			response := `{
      	"scope" : [ "clients.read", "clients.write" ],
      	"client_id" : "00000000-0000-0000-0000-000000000001",
      	"resource_ids" : [ "none" ],
      	"authorized_grant_types" : [ "client_credentials" ],
      	"redirect_uri" : [ "http://ant.path.wildcard/**/passback/*", "http://test1.com" ],
      	"autoapprove" : [ "true" ],
      	"authorities" : [ "clients.read", "clients.write" ],
      	"token_salt" : "1SztLL",
      	"allowedproviders" : [ "uaa", "ldap", "my-saml-provider" ],
      	"name" : "My Client Name",
      	"lastModified" : 1502816030525,
      	"required_user_groups" : [ ],
		"allowpublic" : "true"
      }`

			it.Before(func() {
				server.AppendHandlers(ghttp.CombineHandlers(
					ghttp.VerifyRequest("GET", uaa.ClientsEndpoint+"/00000000-0000-0000-0000-000000000001"),
					ghttp.VerifyHeaderKV("Accept", "application/json"),
					ghttp.RespondWith(http.StatusOK, response),
				))
			})

			it("decodes the allowpublic value", func() {
				client, err := a.GetClient("00000000-0000-0000-0000-000000000001")
				Expect(err).NotTo(HaveOccurred())
				Expect(client.AllowPublic).To(BeTrue())
			})
		})

		when("the client returned from the server contains a resource_ids value that is a string", func() {
			response := `{
        "scope" : [ "clients.read", "clients.write" ],
        "client_id" : "00000000-0000-0000-0000-000000000001",
        "resource_ids" : "none",
        "authorized_grant_types" : [ "client_credentials" ],
        "redirect_uri" : [ "http://ant.path.wildcard/**/passback/*", "http://test1.com" ],
        "autoapprove" : [ "true" ],
        "authorities" : [ "clients.read", "clients.write" ],
        "token_salt" : "1SztLL",
        "allowedproviders" : [ "uaa", "ldap", "my-saml-provider" ],
        "name" : "My Client Name",
        "lastModified" : 1502816030525,
        "required_user_groups" : [ ]
      }`

			it.Before(func() {
				server.AppendHandlers(ghttp.CombineHandlers(
					ghttp.VerifyRequest("GET", uaa.ClientsEndpoint+"/00000000-0000-0000-0000-000000000001"),
					ghttp.VerifyHeaderKV("Accept", "application/json"),
					ghttp.RespondWith(http.StatusOK, response),
				))
			})

			it("decodes the resource_ids value", func() {
				client, err := a.GetClient("00000000-0000-0000-0000-000000000001")
				Expect(err).NotTo(HaveOccurred())
				Expect(client.ResourceIDs).To(Equal([]string{"none"}))
			})
		})

		when("the client returned from the server encodes additionalInformation-backed fields as strings instead of their usual JSON types", func() {
			response := `{
      	"scope" : [ "clients.read", "clients.write" ],
      	"client_id" : "00000000-0000-0000-0000-000000000001",
      	"resource_ids" : [ "none" ],
      	"authorized_grant_types" : [ "client_credentials" ],
      	"redirect_uri" : [ "http://ant.path.wildcard/**/passback/*", "http://test1.com" ],
      	"autoapprove" : [ "true" ],
      	"authorities" : [ "clients.read", "clients.write" ],
      	"token_salt" : "1SztLL",
      	"allowedproviders" : "uaa",
      	"name" : "My Client Name",
      	"lastModified" : "1502816030525",
      	"required_user_groups" : "uaa.admin",
		"approvals_deleted" : "true"
      }`

			it.Before(func() {
				server.AppendHandlers(ghttp.CombineHandlers(
					ghttp.VerifyRequest("GET", uaa.ClientsEndpoint+"/00000000-0000-0000-0000-000000000001"),
					ghttp.VerifyHeaderKV("Accept", "application/json"),
					ghttp.RespondWith(http.StatusOK, response),
				))
			})

			it("decodes the allowedproviders value", func() {
				client, err := a.GetClient("00000000-0000-0000-0000-000000000001")
				Expect(err).NotTo(HaveOccurred())
				Expect(client.AllowedProviders).To(Equal([]string{"uaa"}))
			})

			it("decodes the required_user_groups value", func() {
				client, err := a.GetClient("00000000-0000-0000-0000-000000000001")
				Expect(err).NotTo(HaveOccurred())
				Expect(client.RequiredUserGroups).To(Equal([]string{"uaa.admin"}))
			})

			it("decodes the approvals_deleted value", func() {
				client, err := a.GetClient("00000000-0000-0000-0000-000000000001")
				Expect(err).NotTo(HaveOccurred())
				Expect(client.ApprovalsDeleted).To(BeTrue())
			})

			it("decodes the lastModified value", func() {
				client, err := a.GetClient("00000000-0000-0000-0000-000000000001")
				Expect(err).NotTo(HaveOccurred())
				Expect(client.LastModified).To(Equal(int64(1502816030525)))
			})
		})

		when("the client returned from the server encodes lastModified as a JSON number and allowedproviders/required_user_groups as JSON arrays", func() {
			it.Before(func() {
				server.AppendHandlers(ghttp.CombineHandlers(
					ghttp.VerifyRequest("GET", uaa.ClientsEndpoint+"/00000000-0000-0000-0000-000000000001"),
					ghttp.VerifyHeaderKV("Accept", "application/json"),
					ghttp.RespondWith(http.StatusOK, clientResponse),
				))
			})

			it("decodes the lastModified value", func() {
				client, err := a.GetClient("00000000-0000-0000-0000-000000000001")
				Expect(err).NotTo(HaveOccurred())
				Expect(client.LastModified).To(Equal(int64(1502816030525)))
			})

			it("decodes the allowedproviders value", func() {
				client, err := a.GetClient("00000000-0000-0000-0000-000000000001")
				Expect(err).NotTo(HaveOccurred())
				Expect(client.AllowedProviders).To(Equal([]string{"uaa", "ldap", "my-saml-provider"}))
			})

			it("decodes the (empty) required_user_groups value", func() {
				client, err := a.GetClient("00000000-0000-0000-0000-000000000001")
				Expect(err).NotTo(HaveOccurred())
				Expect(client.RequiredUserGroups).To(Equal([]string{}))
			})
		})
	})

	when("Client.Validate()", func() {
		it("rejects empty grant types", func() {
			client := uaa.Client{}
			err := client.Validate()
			Expect(err.Error()).To(Equal(`grant type must be one of [authorization_code, implicit, password, client_credentials]`))
		})

		when("when authorization_code", func() {
			it("requires client_id", func() {
				client := uaa.Client{
					AuthorizedGrantTypes: []string{"authorization_code"},
					RedirectURI:          []string{"http://localhost:8080"},
					ClientSecret:         "secret",
				}

				err := client.Validate()
				Expect(err).NotTo(BeNil())
				Expect(err.Error()).To(Equal("client_id must be specified in the client definition"))
			})

			it("requires redirect_uri", func() {
				client := uaa.Client{
					ClientID:             "myclient",
					AuthorizedGrantTypes: []string{"authorization_code"},
					ClientSecret:         "secret",
				}
				err := client.Validate()
				Expect(err.Error()).To(Equal("redirect_uri must be specified for authorization_code grant type"))
			})

			it("requires client_secret", func() {
				client := uaa.Client{
					ClientID:             "myclient",
					AuthorizedGrantTypes: []string{"authorization_code"},
					RedirectURI:          []string{"http://localhost:8080"},
				}
				err := client.Validate()
				Expect(err.Error()).To(Equal("client_secret must be specified for authorization_code grant type"))
			})
		})

		when("when implicit", func() {
			it("requires client_id", func() {
				client := uaa.Client{
					AuthorizedGrantTypes: []string{"implicit"},
					RedirectURI:          []string{"http://localhost:8080"},
				}
				err := client.Validate()
				Expect(err).NotTo(BeNil())
				Expect(err.Error()).To(Equal("client_id must be specified in the client definition"))
			})

			it("requires redirect_uri", func() {
				client := uaa.Client{
					ClientID:             "myclient",
					AuthorizedGrantTypes: []string{"implicit"},
				}
				err := client.Validate()
				Expect(err.Error()).To(Equal("redirect_uri must be specified for implicit grant type"))
			})

			it("does not require client_secret", func() {
				client := uaa.Client{
					ClientID:             "someclient",
					AuthorizedGrantTypes: []string{"implicit"},
					RedirectURI:          []string{"http://localhost:8080"},
				}
				err := client.Validate()
				Expect(err).To(BeNil())
			})
		})

		when("when client_credentials", func() {
			it("requires client_id", func() {
				client := uaa.Client{
					AuthorizedGrantTypes: []string{"client_credentials"},
					ClientSecret:         "secret",
				}
				err := client.Validate()
				Expect(err).NotTo(BeNil())
				Expect(err.Error()).To(Equal("client_id must be specified in the client definition"))
			})

			it("requires client_secret", func() {
				client := uaa.Client{
					ClientID:             "myclient",
					AuthorizedGrantTypes: []string{"client_credentials"},
				}
				err := client.Validate()
				Expect(err.Error()).To(Equal("client_secret must be specified for client_credentials grant type"))
			})
		})

		when("when password", func() {
			it("requires client_id", func() {
				client := uaa.Client{
					AuthorizedGrantTypes: []string{"password"},
					RedirectURI:          []string{"http://localhost:8080"},
					ClientSecret:         "secret",
				}
				err := client.Validate()
				Expect(err).NotTo(BeNil())
				Expect(err.Error()).To(Equal("client_id must be specified in the client definition"))
			})
		})
	})

	when("ChangeClientSecret()", func() {
		var (
			s       *httptest.Server
			handler http.Handler
			called  int
			a       *uaa.API
		)

		it.Before(func() {
			RegisterTestingT(t)
			called = 0
			s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				called = called + 1
				Expect(handler).NotTo(BeNil())
				handler.ServeHTTP(w, req)
			}))
			a, _ = uaa.New(s.URL, uaa.WithNoAuthentication())
		})

		it.After(func() {
			if s != nil {
				s.Close()
			}
		})

		it("calls the /oauth/clients/<clientid>/secret endpoint", func() {
			handler = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				Expect(req.Header.Get("Accept")).To(Equal("application/json"))
				Expect(req.Header.Get("Content-Type")).To(Equal("application/json"))
				Expect(req.Method).To(Equal(http.MethodPut))
				Expect(req.URL.Path).To(Equal(uaa.ClientsEndpoint + "/00000000-0000-0000-0000-000000000001/secret"))
				defer req.Body.Close()
				body, _ := ioutil.ReadAll(req.Body)
				Expect(body).To(MatchJSON(`{"clientId": "00000000-0000-0000-0000-000000000001", "secret": "new_secret"}`))
				w.WriteHeader(http.StatusOK)
			})
			err := a.ChangeClientSecret("00000000-0000-0000-0000-000000000001", "new_secret")
			Expect(err).NotTo(HaveOccurred())
			Expect(called).To(Equal(1))
		})

		it("does not panic when error happens during network call", func() {
			handler = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				Expect(req.Header.Get("Accept")).To(Equal("application/json"))
				Expect(req.Header.Get("Content-Type")).To(Equal("application/json"))
				Expect(req.Method).To(Equal(http.MethodPut))
				Expect(req.URL.Path).To(Equal(uaa.ClientsEndpoint + "/00000000-0000-0000-0000-000000000001/secret"))
				defer req.Body.Close()
				body, _ := ioutil.ReadAll(req.Body)
				Expect(body).To(MatchJSON(`{"clientId": "00000000-0000-0000-0000-000000000001", "secret": "new_secret"}`))
				w.WriteHeader(http.StatusUnauthorized)
			})
			err := a.ChangeClientSecret("00000000-0000-0000-0000-000000000001", "new_secret")
			Expect(called).To(Equal(1))
			Expect(err).NotTo(BeNil())
		})
	})

	when("ChangeClientJWT()", func() {
		var (
			s       *httptest.Server
			handler http.Handler
			called  int
			a       *uaa.API
		)

		it.Before(func() {
			RegisterTestingT(t)
			called = 0
			s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				called = called + 1
				Expect(handler).NotTo(BeNil())
				handler.ServeHTTP(w, req)
			}))
			a, _ = uaa.New(s.URL, uaa.WithNoAuthentication())
		})

		it.After(func() {
			if s != nil {
				s.Close()
			}
		})

		it("calls PUT /oauth/clients/<clientid>/clientjwt with jwks_uri", func() {
			handler = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				Expect(req.Header.Get("Accept")).To(Equal("application/json"))
				Expect(req.Header.Get("Content-Type")).To(Equal("application/json"))
				Expect(req.Method).To(Equal(http.MethodPut))
				Expect(req.URL.Path).To(Equal(uaa.ClientsEndpoint + "/myclient/clientjwt"))
				defer req.Body.Close()
				body, _ := ioutil.ReadAll(req.Body)
				Expect(body).To(MatchJSON(`{"client_id":"myclient","changeMode":"ADD","jwks_uri":"https://example.com/jwks"}`))
				w.WriteHeader(http.StatusOK)
			})
			err := a.ChangeClientJWT(uaa.ClientJWTChangeRequest{
				ClientID:   "myclient",
				ChangeMode: uaa.ChangeClientJWTModeAdd,
				JwksURI:    "https://example.com/jwks",
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(called).To(Equal(1))
		})

		it("calls PUT /oauth/clients/<clientid>/clientjwt with a jwks JSON object", func() {
			handler = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				Expect(req.Method).To(Equal(http.MethodPut))
				Expect(req.URL.Path).To(Equal(uaa.ClientsEndpoint + "/myclient/clientjwt"))
				defer req.Body.Close()
				body, _ := ioutil.ReadAll(req.Body)
				Expect(body).To(MatchJSON(`{"client_id":"myclient","changeMode":"ADD","jwks":{"keys":[{"kty":"RSA","kid":"key-1","n":"abc","e":"AQAB"}]}}`))
				w.WriteHeader(http.StatusOK)
			})
			err := a.ChangeClientJWT(uaa.ClientJWTChangeRequest{
				ClientID:   "myclient",
				ChangeMode: uaa.ChangeClientJWTModeAdd,
				Jwks:       json.RawMessage(`{"keys":[{"kty":"RSA","kid":"key-1","n":"abc","e":"AQAB"}]}`),
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(called).To(Equal(1))
		})

		it("calls PUT /oauth/clients/<clientid>/clientjwt with federation JWT trust", func() {
			handler = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				Expect(req.Method).To(Equal(http.MethodPut))
				Expect(req.URL.Path).To(Equal(uaa.ClientsEndpoint + "/myclient/clientjwt"))
				defer req.Body.Close()
				body, _ := ioutil.ReadAll(req.Body)
				Expect(body).To(MatchJSON(`{"client_id":"myclient","changeMode":"ADD","iss":"https://idp.example.com","sub":"service-account","aud":"uaa"}`))
				w.WriteHeader(http.StatusOK)
			})
			err := a.ChangeClientJWT(uaa.ClientJWTChangeRequest{
				ClientID:   "myclient",
				ChangeMode: uaa.ChangeClientJWTModeAdd,
				Issuer:     "https://idp.example.com",
				Subject:    "service-account",
				Audience:   "uaa",
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(called).To(Equal(1))
		})

		it("calls PUT /oauth/clients/<clientid>/clientjwt to delete a key by kid", func() {
			handler = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				Expect(req.Method).To(Equal(http.MethodPut))
				Expect(req.URL.Path).To(Equal(uaa.ClientsEndpoint + "/myclient/clientjwt"))
				defer req.Body.Close()
				body, _ := ioutil.ReadAll(req.Body)
				Expect(body).To(MatchJSON(`{"client_id":"myclient","changeMode":"DELETE","kid":"key-1"}`))
				w.WriteHeader(http.StatusOK)
			})
			err := a.ChangeClientJWT(uaa.ClientJWTChangeRequest{
				ClientID:   "myclient",
				ChangeMode: uaa.ChangeClientJWTModeDelete,
				Kid:        "key-1",
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(called).To(Equal(1))
		})

		it("returns an error when the server responds with an error", func() {
			handler = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
			})
			err := a.ChangeClientJWT(uaa.ClientJWTChangeRequest{
				ClientID:   "myclient",
				ChangeMode: uaa.ChangeClientJWTModeAdd,
				JwksURI:    "https://example.com/jwks",
			})
			Expect(called).To(Equal(1))
			Expect(err).NotTo(BeNil())
		})

		it("returns an error when client_id is empty", func() {
			handler = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				w.WriteHeader(http.StatusOK)
			})
			err := a.ChangeClientJWT(uaa.ClientJWTChangeRequest{
				ChangeMode: uaa.ChangeClientJWTModeAdd,
				JwksURI:    "https://example.com/jwks",
			})
			Expect(called).To(Equal(0))
			Expect(err).To(HaveOccurred())
		})

		it("returns an error when changeMode is DELETE without a kid", func() {
			handler = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				w.WriteHeader(http.StatusOK)
			})
			err := a.ChangeClientJWT(uaa.ClientJWTChangeRequest{
				ClientID:   "myclient",
				ChangeMode: uaa.ChangeClientJWTModeDelete,
			})
			Expect(called).To(Equal(0))
			Expect(err).To(HaveOccurred())
		})
	})
}
