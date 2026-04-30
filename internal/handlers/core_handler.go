package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/content"
	"openolah/internal/extension/core"
	"openolah/internal/extension/resource"
	"openolah/internal/extension/security"
	"openolah/internal/extension/settings"
)

func ListRoleBindings(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 100),
	}

	bindings, err := listRoleBindings(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(bindings))
	for i, b := range bindings {
		items[i] = convertRoleBindingToHaloFormat(b)
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(bindings),
	})
}

func GetRoleBinding(c *gin.Context) {
	name := c.Param("name")

	binding, err := getRoleBinding(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rolebinding not found"})
		return
	}

	c.JSON(http.StatusOK, convertRoleBindingToHaloFormat(*binding))
}

func CreateRoleBinding(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Spec struct {
			RoleRef  security.RoleRef   `json:"roleRef"`
			Subjects []security.Subject `json:"subjects"`
		} `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name := req.Metadata.Name
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	spec := security.RoleBindingSpec{
		RoleRef:  req.Spec.RoleRef,
		Subjects: req.Spec.Subjects,
	}

	binding, err := createRoleBinding(c.Request.Context(), name, spec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertRoleBindingToHaloFormat(*binding))
}

func UpdateRoleBinding(c *gin.Context) {
	name := c.Param("name")

	binding, err := getRoleBinding(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rolebinding not found"})
		return
	}

	var req struct {
		Spec struct {
			RoleRef  security.RoleRef   `json:"roleRef"`
			Subjects []security.Subject `json:"subjects"`
		} `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	binding.Spec.RoleRef = req.Spec.RoleRef
	binding.Spec.Subjects = req.Spec.Subjects

	if err := updateExtension(c.Request.Context(), binding); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertRoleBindingToHaloFormat(*binding))
}

func DeleteRoleBinding(c *gin.Context) {
	name := c.Param("name")

	gvk := resource.GroupVersionKind{
		Group:   security.RoleBindingGroup,
		Version: security.RoleBindingVersion,
		Kind:    security.RoleBindingKind,
	}

	if err := deleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func ListConfigMaps(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 100),
	}

	configMaps, err := listConfigMaps(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(configMaps))
	for i, cm := range configMaps {
		items[i] = convertConfigMapToHaloFormat(cm)
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(configMaps),
	})
}

func GetConfigMap(c *gin.Context) {
	name := c.Param("name")

	cm, err := getConfigMap(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "configmap not found"})
		return
	}

	c.JSON(http.StatusOK, convertConfigMapToHaloFormat(*cm))
}

func CreateConfigMap(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Data map[string]string `json:"data"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name := req.Metadata.Name
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	cm, err := createConfigMap(c.Request.Context(), name, req.Data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertConfigMapToHaloFormat(*cm))
}

func UpdateConfigMap(c *gin.Context) {
	name := c.Param("name")

	cm, err := getConfigMap(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "configmap not found"})
		return
	}

	var req struct {
		Data map[string]string `json:"data"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cm.Data = req.Data

	if err := updateExtension(c.Request.Context(), cm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertConfigMapToHaloFormat(*cm))
}

func DeleteConfigMap(c *gin.Context) {
	name := c.Param("name")

	gvk := resource.GroupVersionKind{
		Group:   settings.ConfigMapGroup,
		Version: settings.ConfigMapVersion,
		Kind:    settings.ConfigMapKind,
	}

	if err := deleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func ListSecrets(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 100),
	}

	secrets, err := listSecrets(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(secrets))
	for i, s := range secrets {
		items[i] = convertSecretToHaloFormat(s)
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(secrets),
	})
}

func GetSecret(c *gin.Context) {
	name := c.Param("name")

	secret, err := getSecret(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "secret not found"})
		return
	}

	c.JSON(http.StatusOK, convertSecretToHaloFormat(*secret))
}

func CreateSecret(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Data map[string]string `json:"data"`
		Type string            `json:"type"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name := req.Metadata.Name
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	secret, err := createSecret(c.Request.Context(), name, req.Data, req.Type)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertSecretToHaloFormat(*secret))
}

func UpdateSecret(c *gin.Context) {
	name := c.Param("name")

	secret, err := getSecret(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "secret not found"})
		return
	}

	var req struct {
		Data map[string]string `json:"data"`
		Type string            `json:"type"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	secret.Data = req.Data
	secret.Type = req.Type

	if err := updateExtension(c.Request.Context(), secret); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertSecretToHaloFormat(*secret))
}

func DeleteSecret(c *gin.Context) {
	name := c.Param("name")

	gvk := resource.GroupVersionKind{
		Group:   settings.SecretGroup,
		Version: settings.SecretVersion,
		Kind:    settings.SecretKind,
	}

	if err := deleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func ListAnnotationSettings(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 100),
	}

	settingsList, err := listAnnotationSettings(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(settingsList))
	for i, s := range settingsList {
		items[i] = convertAnnotationSettingToHaloFormat(s)
	}

	c.JSON(http.StatusOK, items)
}

func GetAnnotationSetting(c *gin.Context) {
	name := c.Param("name")

	setting, err := getAnnotationSetting(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "annotation setting not found"})
		return
	}

	c.JSON(http.StatusOK, convertAnnotationSettingToHaloFormat(*setting))
}

func CreateAnnotationSetting(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Spec settings.AnnotationSettingSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name := req.Metadata.Name
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	setting, err := createAnnotationSetting(c.Request.Context(), name, req.Spec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertAnnotationSettingToHaloFormat(*setting))
}

func UpdateAnnotationSetting(c *gin.Context) {
	name := c.Param("name")

	setting, err := getAnnotationSetting(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "annotation setting not found"})
		return
	}

	var req struct {
		Spec settings.AnnotationSettingSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	setting.Spec = req.Spec

	if err := updateExtension(c.Request.Context(), setting); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertAnnotationSettingToHaloFormat(*setting))
}

func DeleteAnnotationSetting(c *gin.Context) {
	name := c.Param("name")

	gvk := resource.GroupVersionKind{
		Group:   settings.AnnotationSettingGroup,
		Version: settings.AnnotationSettingVersion,
		Kind:    settings.AnnotationSettingKind,
	}

	if err := deleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func ListCounters(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 100),
	}

	counters, err := listCounters(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(counters))
	for i, counter := range counters {
		items[i] = convertCounterToHaloFormat(counter)
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(counters),
	})
}

func GetCounter(c *gin.Context) {
	name := c.Query("name")

	counter, err := getCounter(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "counter not found"})
		return
	}

	c.JSON(http.StatusOK, convertCounterToHaloFormat(*counter))
}

func CreateCounter(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Spec core.CounterSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name := req.Metadata.Name
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	counter, err := createCounter(c.Request.Context(), name, req.Spec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertCounterToHaloFormat(*counter))
}

func UpdateCounter(c *gin.Context) {
	name := c.Query("name")

	counter, err := getCounter(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "counter not found"})
		return
	}

	var req struct {
		Spec core.CounterSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	counter.Spec = req.Spec

	if err := updateExtension(c.Request.Context(), counter); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertCounterToHaloFormat(*counter))
}

func DeleteCounter(c *gin.Context) {
	name := c.Query("name")

	gvk := resource.GroupVersionKind{
		Group:   core.CounterGroup,
		Version: core.CounterVersion,
		Kind:    core.CounterKind,
	}

	if err := deleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func ListAuthProviders(c *gin.Context) {
	providers, err := listAuthProviders(c.Request.Context(), resource.ListOptions{
		Page:     1,
		PageSize: 100,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(providers))
	for i, p := range providers {
		items[i] = convertAuthProviderToListedFormat(p)
	}

	c.JSON(http.StatusOK, items)
}

func GetAuthProvider(c *gin.Context) {
	name := c.Param("name")

	provider, err := getAuthProvider(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "auth provider not found"})
		return
	}

	c.JSON(http.StatusOK, convertAuthProviderToHaloFormat(*provider))
}

func CreateAuthProvider(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Spec core.AuthProviderSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name := req.Metadata.Name
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	provider, err := createAuthProvider(c.Request.Context(), name, req.Spec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertAuthProviderToHaloFormat(*provider))
}

func UpdateAuthProvider(c *gin.Context) {
	name := c.Param("name")

	provider, err := getAuthProvider(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "auth provider not found"})
		return
	}

	var req struct {
		Spec core.AuthProviderSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	provider.Spec = req.Spec

	if err := updateExtension(c.Request.Context(), provider); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertAuthProviderToHaloFormat(*provider))
}

func DeleteAuthProvider(c *gin.Context) {
	name := c.Param("name")

	gvk := resource.GroupVersionKind{
		Group:   core.AuthProviderGroup,
		Version: core.AuthProviderVersion,
		Kind:    core.AuthProviderKind,
	}

	if err := deleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func EnableAuthProvider(c *gin.Context) {
	name := c.Param("name")

	provider, err := getAuthProvider(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "auth provider not found"})
		return
	}

	provider.Spec.Enabled = true

	if err := updateExtension(c.Request.Context(), provider); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "enabled"})
}

func DisableAuthProvider(c *gin.Context) {
	name := c.Param("name")

	provider, err := getAuthProvider(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "auth provider not found"})
		return
	}

	provider.Spec.Enabled = false

	if err := updateExtension(c.Request.Context(), provider); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "disabled"})
}

func ListComments(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "size", 100),
	}

	comments, err := listComments(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(comments))
	for i, comment := range comments {
		items[i] = convertCommentToHaloFormat(comment)
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(comments),
	})
}

func GetComment(c *gin.Context) {
	name := c.Param("name")

	comment, err := getComment(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "comment not found"})
		return
	}

	c.JSON(http.StatusOK, convertCommentToHaloFormat(*comment))
}

func CreateComment(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Spec content.CommentSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name := req.Metadata.Name
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	comment, err := createComment(c.Request.Context(), name, req.Spec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertCommentToHaloFormat(*comment))
}

func UpdateComment(c *gin.Context) {
	name := c.Param("name")

	comment, err := getComment(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "comment not found"})
		return
	}

	var req struct {
		Spec content.CommentSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	comment.Spec = req.Spec

	if err := updateExtension(c.Request.Context(), comment); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertCommentToHaloFormat(*comment))
}

func DeleteComment(c *gin.Context) {
	name := c.Param("name")

	gvk := resource.GroupVersionKind{
		Group:   content.CommentGroup,
		Version: content.CommentVersion,
		Kind:    content.CommentKind,
	}

	if err := deleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func CreateReply(c *gin.Context) {
	commentName := c.Param("name")

	parentComment, err := getComment(c.Request.Context(), commentName)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "comment not found"})
		return
	}

	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Spec content.CommentSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name := req.Metadata.Name
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	req.Spec.SubjectRef = parentComment.Spec.SubjectRef

	comment, err := createComment(c.Request.Context(), name, req.Spec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertCommentToHaloFormat(*comment))
}

func convertRoleBindingToHaloFormat(binding security.RoleBinding) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": security.RoleBindingGroup + "/" + security.RoleBindingVersion,
		"kind":       security.RoleBindingKind,
		"metadata": map[string]interface{}{
			"name":              binding.Metadata.Name,
			"creationTimestamp": binding.Metadata.CreationTimestamp,
			"labels":            binding.Metadata.Labels,
		},
		"spec": map[string]interface{}{
			"roleRef":  binding.Spec.RoleRef,
			"subjects": binding.Spec.Subjects,
		},
	}
}

func convertConfigMapToHaloFormat(cm settings.ConfigMap) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": settings.ConfigMapGroup + "/" + settings.ConfigMapVersion,
		"kind":       settings.ConfigMapKind,
		"metadata": map[string]interface{}{
			"name":              cm.Metadata.Name,
			"creationTimestamp": cm.Metadata.CreationTimestamp,
			"labels":            cm.Metadata.Labels,
		},
		"data": cm.Data,
	}
}

func convertSecretToHaloFormat(secret settings.Secret) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": settings.SecretGroup + "/" + settings.SecretVersion,
		"kind":       settings.SecretKind,
		"metadata": map[string]interface{}{
			"name":              secret.Metadata.Name,
			"creationTimestamp": secret.Metadata.CreationTimestamp,
			"labels":            secret.Metadata.Labels,
		},
		"data": secret.Data,
		"type": secret.Type,
	}
}

func convertAnnotationSettingToHaloFormat(setting settings.AnnotationSetting) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": settings.AnnotationSettingGroup + "/" + settings.AnnotationSettingVersion,
		"kind":       settings.AnnotationSettingKind,
		"metadata": map[string]interface{}{
			"name":              setting.Metadata.Name,
			"creationTimestamp": setting.Metadata.CreationTimestamp,
			"labels":            setting.Metadata.Labels,
		},
		"spec": setting.Spec,
	}
}

func convertCounterToHaloFormat(counter core.Counter) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": core.CounterGroup + "/" + core.CounterVersion,
		"kind":       core.CounterKind,
		"metadata": map[string]interface{}{
			"name":              counter.Metadata.Name,
			"creationTimestamp": counter.Metadata.CreationTimestamp,
			"labels":            counter.Metadata.Labels,
		},
		"spec": counter.Spec,
	}
}

func convertAuthProviderToHaloFormat(provider core.AuthProvider) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": core.AuthProviderGroup + "/" + core.AuthProviderVersion,
		"kind":       core.AuthProviderKind,
		"metadata": map[string]interface{}{
			"name":              provider.Metadata.Name,
			"creationTimestamp": provider.Metadata.CreationTimestamp,
			"labels":            provider.Metadata.Labels,
		},
		"spec": provider.Spec,
	}
}

func convertAuthProviderToListedFormat(provider core.AuthProvider) map[string]interface{} {
	authType := "FORM"
	if _, ok := provider.Metadata.Labels["auth.halo.run/oauth2"]; ok {
		authType = "OAUTH2"
	}
	return map[string]interface{}{
		"name":              provider.Metadata.Name,
		"displayName":       provider.Spec.DisplayName,
		"description":       "",
		"logo":              "",
		"website":           "",
		"authenticationUrl": "",
		"helpPage":          "",
		"bindingUrl":        "",
		"unbindingUrl":      "",
		"authType":          authType,
		"isBound":           false,
		"enabled":           provider.Spec.Enabled,
		"priority":          0,
		"supportsBinding":   false,
		"privileged":        false,
	}
}

func convertCommentToHaloFormat(comment content.Comment) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": content.CommentGroup + "/" + content.CommentVersion,
		"kind":       content.CommentKind,
		"metadata": map[string]interface{}{
			"name":              comment.Metadata.Name,
			"creationTimestamp": comment.Metadata.CreationTimestamp,
			"labels":            comment.Metadata.Labels,
		},
		"spec":   comment.Spec,
		"status": comment.Status,
	}
}
