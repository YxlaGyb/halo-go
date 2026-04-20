package seo

import (
	"context"
	"fmt"
	"sync"
	"time"

	"openolah/internal/extension/resource"
	"openolah/internal/extension/settings"
)

const SEOConfigMapName = "seo-settings"

type SEOMetadata struct {
	Title         string
	Description   string
	Keywords      string
	Author        string
	OgTitle       string
	OgDescription string
	OgImage       string
	OgURL         string
	OgType        string
	TcTitle       string
	TcDescription string
	TcImage       string
	TcCard        string
	Canonical     string
	Robots        string
}

type SEOKey string

const (
	SEOKeySiteTitle       SEOKey = "seo_site_title"
	SEOKeySiteDescription SEOKey = "seo_site_description"
	SEOKeySiteKeywords    SEOKey = "seo_site_keywords"
	SEOKeySiteAuthor      SEOKey = "seo_site_author"
	SEOKeyOgTitle         SEOKey = "seo_og_title"
	SEOKeyOgDescription   SEOKey = "seo_og_description"
	SEOKeyOgImage         SEOKey = "seo_og_image"
	SEOKeyOgType          SEOKey = "seo_og_type"
	SEOKeyTcTitle         SEOKey = "seo_tc_title"
	SEOKeyTcDescription   SEOKey = "seo_tc_description"
	SEOKeyTcImage         SEOKey = "seo_tc_image"
	SEOKeyTcCard          SEOKey = "seo_tc_card"
	SEOKeyRobots          SEOKey = "seo_robots"
)

type SEOManager struct {
	client   resource.ExtensionClient
	cache    map[string]string
	cacheMu  sync.RWMutex
	cacheTTL time.Duration
}

func NewSEOManager(client resource.ExtensionClient) *SEOManager {
	return &SEOManager{
		client:   client,
		cache:    make(map[string]string),
		cacheTTL: 1 * time.Hour,
	}
}

func (s *SEOManager) getConfigMap(ctx context.Context) (*settings.ConfigMap, error) {
	configMap := &settings.ConfigMap{}
	err := s.client.Get(ctx, SEOConfigMapName, configMap)
	if err != nil {
		return nil, err
	}
	return configMap, nil
}

func (s *SEOManager) getOrCreateConfigMap(ctx context.Context) (*settings.ConfigMap, error) {
	configMap, err := s.getConfigMap(ctx)
	if err != nil {
		configMap = settings.NewConfigMap(SEOConfigMapName)
		configMap.Data = make(map[string]string)
		if err := s.client.Create(ctx, configMap); err != nil {
			return nil, err
		}
	}
	return configMap, nil
}

func (s *SEOManager) GetSetting(ctx context.Context, key SEOKey) (string, error) {
	cacheKey := string(key)

	s.cacheMu.RLock()
	if val, ok := s.cache[cacheKey]; ok {
		s.cacheMu.RUnlock()
		return val, nil
	}
	s.cacheMu.RUnlock()

	configMap, err := s.getConfigMap(ctx)
	if err != nil {
		return "", nil
	}

	if configMap.Data == nil {
		return "", nil
	}

	value := configMap.Data[string(key)]

	s.cacheMu.Lock()
	s.cache[cacheKey] = value
	s.cacheMu.Unlock()

	return value, nil
}

func (s *SEOManager) SetSetting(ctx context.Context, key SEOKey, value string) error {
	configMap, err := s.getOrCreateConfigMap(ctx)
	if err != nil {
		return err
	}

	if configMap.Data == nil {
		configMap.Data = make(map[string]string)
	}

	configMap.Data[string(key)] = value

	if err := s.client.Update(ctx, configMap); err != nil {
		return err
	}

	s.cacheMu.Lock()
	s.cache[string(key)] = value
	s.cacheMu.Unlock()

	return nil
}

func (s *SEOManager) GetMetadata(ctx context.Context) (*SEOMetadata, error) {
	title, err := s.GetSetting(ctx, SEOKeySiteTitle)
	if err != nil {
		return nil, fmt.Errorf("failed to get site title: %w", err)
	}

	description, err := s.GetSetting(ctx, SEOKeySiteDescription)
	if err != nil {
		return nil, fmt.Errorf("failed to get site description: %w", err)
	}

	keywords, err := s.GetSetting(ctx, SEOKeySiteKeywords)
	if err != nil {
		return nil, fmt.Errorf("failed to get site keywords: %w", err)
	}

	author, err := s.GetSetting(ctx, SEOKeySiteAuthor)
	if err != nil {
		return nil, fmt.Errorf("failed to get site author: %w", err)
	}

	ogTitle, err := s.GetSetting(ctx, SEOKeyOgTitle)
	if err != nil {
		return nil, fmt.Errorf("failed to get OG title: %w", err)
	}

	ogDescription, err := s.GetSetting(ctx, SEOKeyOgDescription)
	if err != nil {
		return nil, fmt.Errorf("failed to get OG description: %w", err)
	}

	ogImage, err := s.GetSetting(ctx, SEOKeyOgImage)
	if err != nil {
		return nil, fmt.Errorf("failed to get OG image: %w", err)
	}

	ogType, err := s.GetSetting(ctx, SEOKeyOgType)
	if err != nil {
		return nil, fmt.Errorf("failed to get OG type: %w", err)
	}

	tcTitle, err := s.GetSetting(ctx, SEOKeyTcTitle)
	if err != nil {
		return nil, fmt.Errorf("failed to get TC title: %w", err)
	}

	tcDescription, err := s.GetSetting(ctx, SEOKeyTcDescription)
	if err != nil {
		return nil, fmt.Errorf("failed to get TC description: %w", err)
	}

	tcImage, err := s.GetSetting(ctx, SEOKeyTcImage)
	if err != nil {
		return nil, fmt.Errorf("failed to get TC image: %w", err)
	}

	tcCard, err := s.GetSetting(ctx, SEOKeyTcCard)
	if err != nil {
		return nil, fmt.Errorf("failed to get TC card: %w", err)
	}

	robots, err := s.GetSetting(ctx, SEOKeyRobots)
	if err != nil {
		return nil, fmt.Errorf("failed to get robots: %w", err)
	}

	if ogTitle == "" {
		ogTitle = title
	}
	if ogDescription == "" {
		ogDescription = description
	}
	if tcTitle == "" {
		tcTitle = ogTitle
	}
	if tcDescription == "" {
		tcDescription = ogDescription
	}
	if tcImage == "" {
		tcImage = ogImage
	}
	if tcCard == "" {
		tcCard = "summary_large_image"
	}
	if ogType == "" {
		ogType = "website"
	}
	if robots == "" {
		robots = "index, follow"
	}

	return &SEOMetadata{
		Title:         title,
		Description:   description,
		Keywords:      keywords,
		Author:        author,
		OgTitle:       ogTitle,
		OgDescription: ogDescription,
		OgImage:       ogImage,
		OgType:        ogType,
		TcTitle:       tcTitle,
		TcDescription: tcDescription,
		TcImage:       tcImage,
		TcCard:        tcCard,
		Robots:        robots,
	}, nil
}

func (s *SEOManager) GetMetadataMap(ctx context.Context) (map[string]string, error) {
	metadata, err := s.GetMetadata(ctx)
	if err != nil {
		return nil, err
	}

	result := map[string]string{
		"title":          metadata.Title,
		"description":    metadata.Description,
		"keywords":       metadata.Keywords,
		"author":         metadata.Author,
		"og_title":       metadata.OgTitle,
		"og_description": metadata.OgDescription,
		"og_image":       metadata.OgImage,
		"og_type":        metadata.OgType,
		"tc_title":       metadata.TcTitle,
		"tc_description": metadata.TcDescription,
		"tc_image":       metadata.TcImage,
		"tc_card":        metadata.TcCard,
		"robots":         metadata.Robots,
	}

	return result, nil
}

func (s *SEOManager) SetMetadata(ctx context.Context, metadata *SEOMetadata) error {
	if metadata.Title != "" {
		if err := s.SetSetting(ctx, SEOKeySiteTitle, metadata.Title); err != nil {
			return err
		}
	}

	if metadata.Description != "" {
		if err := s.SetSetting(ctx, SEOKeySiteDescription, metadata.Description); err != nil {
			return err
		}
	}

	if metadata.Keywords != "" {
		if err := s.SetSetting(ctx, SEOKeySiteKeywords, metadata.Keywords); err != nil {
			return err
		}
	}

	if metadata.Author != "" {
		if err := s.SetSetting(ctx, SEOKeySiteAuthor, metadata.Author); err != nil {
			return err
		}
	}

	if metadata.OgTitle != "" {
		if err := s.SetSetting(ctx, SEOKeyOgTitle, metadata.OgTitle); err != nil {
			return err
		}
	}

	if metadata.OgDescription != "" {
		if err := s.SetSetting(ctx, SEOKeyOgDescription, metadata.OgDescription); err != nil {
			return err
		}
	}

	if metadata.OgImage != "" {
		if err := s.SetSetting(ctx, SEOKeyOgImage, metadata.OgImage); err != nil {
			return err
		}
	}

	if metadata.OgType != "" {
		if err := s.SetSetting(ctx, SEOKeyOgType, metadata.OgType); err != nil {
			return err
		}
	}

	if metadata.TcTitle != "" {
		if err := s.SetSetting(ctx, SEOKeyTcTitle, metadata.TcTitle); err != nil {
			return err
		}
	}

	if metadata.TcDescription != "" {
		if err := s.SetSetting(ctx, SEOKeyTcDescription, metadata.TcDescription); err != nil {
			return err
		}
	}

	if metadata.TcImage != "" {
		if err := s.SetSetting(ctx, SEOKeyTcImage, metadata.TcImage); err != nil {
			return err
		}
	}

	if metadata.TcCard != "" {
		if err := s.SetSetting(ctx, SEOKeyTcCard, metadata.TcCard); err != nil {
			return err
		}
	}

	if metadata.Robots != "" {
		if err := s.SetSetting(ctx, SEOKeyRobots, metadata.Robots); err != nil {
			return err
		}
	}

	return nil
}

func (s *SEOManager) ClearCache() {
	s.cacheMu.Lock()
	s.cache = make(map[string]string)
	s.cacheMu.Unlock()
}
