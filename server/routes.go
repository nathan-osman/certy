package server

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nathan-osman/certy/storage"
	"github.com/nathan-osman/certy/templates/pages"
)

var (
	errInvalidFmt = errors.New("invalid format specified")
)

func (s *Server) e404Handler(c *gin.Context) {
	c.Render(http.StatusNotFound, &templRenderer{
		component: pages.Error404(),
	})
}

func (s *Server) errorHandler(c *gin.Context, err any) {
	msg := "an unknown error has occurred"
	switch v := err.(type) {
	case string:
		msg = v
	case error:
		msg = v.Error()
	}
	c.Render(http.StatusInternalServerError, &templRenderer{
		component: pages.Error(
			"Something Went Wrong",
			"An error was encountered while trying to display the page",
			msg,
			captureStack(),
		),
	})
	c.Abort()
}

func (s *Server) index(c *gin.Context) {
	c.Render(http.StatusOK, &templRenderer{
		component: pages.Index(s.storage.GetRootCertificates()),
	})
}

func (s *Server) certView(c *gin.Context, p string) {
	v, err := s.storage.GetCertificate(p)
	if err != nil {
		panic(err)
	}
	c.Render(http.StatusOK, &templRenderer{
		component: pages.CertView(),
		cert:      v,
	})
}

func (s *Server) certNew(c *gin.Context, p string) {
	var (
		cert *storage.Certificate
		form = &storage.CreateCertificateParams{
			KeyType:  storage.KeyTypeRSA,
			KeyBits:  2048,
			KeyCurve: storage.KeyCurveP384,
		}
	)
	if p != "" {
		v, err := s.storage.GetCertificate(p)
		if err != nil {
			panic(err)
		}
		cert = v
	}
	if c.Request.Method == http.MethodPost {
		if err := c.ShouldBind(form); err != nil {
			panic(err)
		}
		v, err := s.storage.CreateCertificate(p, form)
		if err != nil {
			panic(err)
		}
		c.Redirect(
			http.StatusSeeOther,
			fmt.Sprintf("/%s", v.Path),
		)
		return
	} else {
		if cert != nil {
			sub := cert.X509.Subject
			form.Organization = ifPresent(sub.Organization)
			form.OrganizationalUnit = ifPresent(sub.OrganizationalUnit)
			form.Country = ifPresent(sub.Country)
			form.Province = ifPresent(sub.Province)
			form.Locality = ifPresent(sub.Locality)
			form.StreetAddress = ifPresent(sub.StreetAddress)
			form.PostalCode = ifPresent(sub.PostalCode)
		} else {
			form.CanSign = true
			form.AllowChaining = true
		}
	}
	c.Render(http.StatusOK, &templRenderer{
		component: pages.CertNew(form),
		cert:      cert,
	})
}

func (s *Server) certValidate(c *gin.Context, p string) {
	v, err := s.storage.GetCertificate(p)
	if err != nil {
		panic(err)
	}
	r, err := s.storage.ValidateCertificate(v.Path)
	if err != nil {
		panic(err)
	}
	c.Render(http.StatusOK, &templRenderer{
		component: pages.CertValidate(r),
		cert:      v,
	})
}

func (s *Server) certExport(c *gin.Context, p string) {
	v, err := s.storage.GetCertificate(p)
	if err != nil {
		panic(err)
	}
	var (
		b         []byte
		suffix    string
		extension string
		mime      = "application/x-pem-file"
	)
	switch c.Query("f") {
	case "cert_pem":
		b, err = s.storage.ExportCertificatePEM(p)
		extension = "pem"
	case "cert_der":
		b, err = s.storage.ExportCertificateDER(p)
		extension = "cer"
		mime = "application/pkix-cert"
	case "cert_pkcs7":
		b, err = s.storage.ExportCertificatePKCS7(p)
		extension = "p7b"
		mime = "application/x-pkcs7-certificates"
	case "chain_pem":
		b, err = s.storage.ExportCertificateChainPEM(p)
		suffix = "-chain"
		extension = "pem"
	case "pub_key":
		b, err = s.storage.ExportPublicKeyPEM(p)
		extension = "pub"
	case "priv_key":
		b, err = s.storage.ExportPrivateKeyPEM(p)
		extension = "key"
	default:
		panic(errInvalidFmt)
	}
	if err != nil {
		panic(err)
	}
	downloadCert(c, mime, b, v, suffix, extension)
}

func (s *Server) certPKCS12(c *gin.Context, p string) {
	form := &storage.ExportCertificatePKCS12Params{}
	v, err := s.storage.GetCertificate(p)
	if err != nil {
		panic(err)
	}
	if c.Request.Method == http.MethodPost {
		if err := c.ShouldBind(form); err != nil {
			panic(err)
		}
		b, err := s.storage.ExportCertificatePKCS12(p, form)
		if err != nil {
			panic(err)
		}
		downloadCert(c, "application/x-pkcs12", b, v, "", "p12")
		return
	}
	c.Render(http.StatusOK, &templRenderer{
		component: pages.CertPKCS12(form),
		cert:      v,
	})
}

func (s *Server) certDelete(c *gin.Context, p string) {
	v, err := s.storage.GetCertificate(p)
	if err != nil {
		panic(err)
	}
	if c.Request.Method == http.MethodPost {
		if err := s.storage.DeleteCertificate(p); err != nil {
			panic(err)
		}
		if len(v.Parents) != 0 {
			c.Redirect(
				http.StatusSeeOther,
				fmt.Sprintf(
					"/%s",
					v.Parents[len(v.Parents)-1].Path,
				),
			)
		} else {
			c.Redirect(http.StatusSeeOther, "/")
		}
		return
	}
	c.Render(http.StatusOK, &templRenderer{
		component: pages.CertDelete(),
		cert:      v,
	})
}
