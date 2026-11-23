package domain

import (
	"crypto/rand"
	"encoding/base64"
	"time"
)

type ApiKey struct {
	Id         int        `json:"id"`
	Apikey     string     `json:"apikey"`
	CreateTime time.Time  `json:"create_time"`
	ExpireTime *time.Time `json:"expire_time"`
	IsRevoked  bool       `json:"is_revoked"`
	RevokeTime *time.Time `json:"revoke_time"`
	UserID     int        `json:"user_id"`
}

func generateApiKey() string {
	b := make([]byte, 12)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func NewApiKey(userId int) *ApiKey {
	return &ApiKey{
		Apikey:     generateApiKey(),
		CreateTime: time.Now(),
		UserID:     userId,
	}
}

func (apikey *ApiKey) IsValid() bool {
	if apikey.IsRevoked {
		return false
	} else if apikey.ExpireTime != nil && time.Now().After(*apikey.ExpireTime) {
		return false
	}
	return true
}
