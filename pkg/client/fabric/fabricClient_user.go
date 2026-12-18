package fabric

import (
	"encoding/hex"
	"fmt"
	"github.com/BSNDA/PCNGateway-Go-SDK/pkg/core/entity/base"

	"errors"
	"github.com/BSNDA/PCNGateway-Go-SDK/pkg/core/entity/msp"
	"github.com/BSNDA/bsn-sdk-crypto/key"
	"github.com/wonderivan/logger"

	userreq "github.com/BSNDA/PCNGateway-Go-SDK/pkg/core/entity/req/fabric/user"
	userres "github.com/BSNDA/PCNGateway-Go-SDK/pkg/core/entity/res/fabric/user"
)

const (
	RegisterUser = "user/register"
	EnrollUser   = "user/enroll"
)

// RegisterUser register sub user
func (c *FabricClient) RegisterUser(body userreq.RegisterReqDataBody) (*userres.RegisterResData, error) {

	req := &userreq.RegisterReqData{}
	req.Header = c.GetHeader()
	req.Body = body
	res := &userres.RegisterResData{}

	err := c.Call(RegisterUser, req, res)
	if err != nil {
		return nil, fmt.Errorf("call %s has error: %w", RegisterUser, err)
	}
	return res, nil
}

// EnrollUser enroll sub user certificate and store to local folder and FabricClient.Users
func (c *FabricClient) EnrollUser(body userreq.RegisterReqDataBody) (*userres.EnrollResData, error) {

	enrollBody := userreq.EnrollReqDataBody{
		Name:   body.Name,
		Secret: body.Secret,
	}

	privKey, err := key.NewPrivateKeyByGen(c.appInfo.AlgorithmType.ToKeyType())
	if err != nil {
		return nil, fmt.Errorf("Generate private key has error: %w", err)
	}

	csrReq := key.NewCertificateRequest(c.subUserCertName(enrollBody.Name))

	csrBytes, err := privKey.GenCSR(csrReq)
	if err != nil {
		return nil, fmt.Errorf("Generate csr has error: %w", err)
	}

	rawKey, err := privKey.KeyPEM()
	if err != nil {
		return nil, fmt.Errorf("privateKey to PEM has error: %w", err)
	}

	// save key
	err = c.keyOpts.StoreKey(rawKey, hex.EncodeToString(privKey.SKI()))
	if err != nil {
		return nil, fmt.Errorf("save privateKey has error: %w", err)
	}

	user := c.newUser(body.Name)
	user.PrivateKey = privKey

	enrollBody.CsrPem = string(csrBytes)
	res, err := c.enroll(enrollBody)
	if err != nil {
		return nil, err
	}

	if res.Header.Code == base.Header_error_code {
		return nil, errors.New(res.Header.Msg)
	}

	user.EnrollmentCertificate = []byte(res.Body.Cert)
	err = c.userOpts.Store(user)
	if err != nil {
		logger.Warn("user [%s] cert store has error : %s", user.UserName, err.Error())
	}

	c.users[body.Name] = user

	return res, nil
}

// enroll enroll sub user certificate
func (c *FabricClient) enroll(body userreq.EnrollReqDataBody) (*userres.EnrollResData, error) {

	req := &userreq.EnrollReqData{}
	req.Header = c.GetHeader()
	req.Body = body

	res := &userres.EnrollResData{}

	err := c.Call(EnrollUser, req, res)
	if err != nil {
		return nil, fmt.Errorf("call %s has error: %w", EnrollUser, err)
	}
	return res, nil

}

func (c *FabricClient) newUser(userName string) *msp.UserData {
	user := &msp.UserData{
		UserName: userName,
		AppCode:  c.appInfo.AppCode,
		MspId:    c.appInfo.MspId,
		TxHash:   c.appInfo.TxHash(),
	}

	return user
}

// LoadUser load user from local store , before, the cache is checked from the client users
func (c *FabricClient) LoadUser(userName string) (*msp.UserData, error) {
	if userName == "" {
		return nil, errors.New("userName can not be empty")
	}
	user, ok := c.users[userName]
	if ok {
		return user, nil
	}

	user = c.newUser(userName)
	err := c.userOpts.Load(user)
	if err != nil {
		return nil, err
	}

	puk, err := key.NewPublicProvider(c.appInfo.AlgorithmType.ToKeyType(), string(user.EnrollmentCertificate))
	if err != nil {
		return nil, fmt.Errorf("cert pem load has error: %w", err)
	}

	alias := hex.EncodeToString(puk.SKI())

	rawkey, err := c.keyOpts.LoadKey(alias)
	if err != nil {
		return nil, fmt.Errorf("load private key has error: %w", err)
	}

	k, err := key.NewPrivateKeyProvider(c.appInfo.AlgorithmType.ToKeyType(), string(rawkey))
	if err != nil {
		return nil, fmt.Errorf("new private key provider has error: %w", err)
	}

	user.PrivateKey = k
	c.users[userName] = user
	return user, nil
}
