package handler

import (
	"net/http"
	"strconv"

	feedv1 "anonet/gen/feed/v1"
	identityv1 "anonet/gen/identity/v1"
	postv1 "anonet/gen/post/v1"
	profilev1 "anonet/gen/profile/v1"
	socialv1 "anonet/gen/social/v1"
	"anonet/internal/gateway/middleware"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type API struct {
	Identity identityv1.IdentityServiceClient
	Profile  profilev1.ProfileServiceClient
	Post     postv1.PostServiceClient
	Social   socialv1.SocialServiceClient
	Feed     feedv1.FeedServiceClient
}

func (a *API) Register(r *gin.Engine, auth gin.HandlerFunc) {
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := r.Group("/v1")
	{
		authGroup := v1.Group("/auth")
		authGroup.POST("/anonymous", a.createAnonymous)
		authGroup.POST("/recover", a.recover)
		authGroup.POST("/refresh", a.refresh)

		me := v1.Group("/me", auth)
		me.GET("/profile", a.getMyProfile)
		me.PUT("/profile", a.upsertMyProfile)

		v1.GET("/profiles/:id", a.getProfile)

		posts := v1.Group("/posts", auth)
		posts.POST("", a.createPost)
		posts.GET("/author/:id", a.listAuthorPosts)
		posts.GET("/:id", a.getPost)
		posts.DELETE("/:id", a.deletePost)
		posts.POST("/:id/like", a.likePost)
		posts.DELETE("/:id/like", a.unlikePost)

		social := v1.Group("/social", auth)
		social.POST("/follow/:id", a.follow)
		social.DELETE("/follow/:id", a.unfollow)
		social.GET("/following", a.listFollowing)
		social.GET("/followers", a.listFollowers)

		feed := v1.Group("/feed", auth)
		feed.GET("/home", a.homeFeed)
		feed.GET("/discover", a.discoverFeed)
	}
}

func (a *API) createAnonymous(c *gin.Context) {
	resp, err := a.Identity.CreateAnonymous(c.Request.Context(), &identityv1.CreateAnonymousRequest{})
	if err != nil {
		writeGRPCError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"identity_id":     resp.GetIdentityId(),
		"access_token":    resp.GetAccessToken(),
		"refresh_token":   resp.GetRefreshToken(),
		"recovery_code":   resp.GetRecoveryCode(),
		"expires_at_unix": resp.GetExpiresAtUnix(),
	})
}

func (a *API) recover(c *gin.Context) {
	var body struct {
		RecoveryCode string `json:"recovery_code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := a.Identity.Recover(c.Request.Context(), &identityv1.RecoverRequest{RecoveryCode: body.RecoveryCode})
	if err != nil {
		writeGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"identity_id":     resp.GetIdentityId(),
		"access_token":    resp.GetAccessToken(),
		"refresh_token":   resp.GetRefreshToken(),
		"recovery_code":   resp.GetRecoveryCode(),
		"expires_at_unix": resp.GetExpiresAtUnix(),
	})
}

func (a *API) refresh(c *gin.Context) {
	var body struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := a.Identity.Refresh(c.Request.Context(), &identityv1.RefreshRequest{RefreshToken: body.RefreshToken})
	if err != nil {
		writeGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"access_token":    resp.GetAccessToken(),
		"refresh_token":   resp.GetRefreshToken(),
		"expires_at_unix": resp.GetExpiresAtUnix(),
	})
}

func (a *API) getMyProfile(c *gin.Context) {
	id := middleware.IdentityID(c)
	resp, err := a.Profile.Get(c.Request.Context(), &profilev1.GetProfileRequest{IdentityId: id})
	if err != nil {
		writeGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, profileJSON(resp))
}

func (a *API) upsertMyProfile(c *gin.Context) {
	var body struct {
		Nickname  string `json:"nickname" binding:"required"`
		Bio       string `json:"bio"`
		AvatarURL string `json:"avatar_url"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := a.Profile.Upsert(c.Request.Context(), &profilev1.UpsertProfileRequest{
		IdentityId: middleware.IdentityID(c),
		Nickname:   body.Nickname,
		Bio:        body.Bio,
		AvatarUrl:  body.AvatarURL,
	})
	if err != nil {
		writeGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, profileJSON(resp))
}

func (a *API) getProfile(c *gin.Context) {
	resp, err := a.Profile.Get(c.Request.Context(), &profilev1.GetProfileRequest{IdentityId: c.Param("id")})
	if err != nil {
		writeGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, profileJSON(resp))
}

func (a *API) createPost(c *gin.Context) {
	var body struct {
		Body string `json:"body" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := a.Post.Create(c.Request.Context(), &postv1.CreatePostRequest{
		AuthorId: middleware.IdentityID(c),
		Body:     body.Body,
	})
	if err != nil {
		writeGRPCError(c, err)
		return
	}
	// Best-effort feed ingest if NATS is down (gateway can push directly).
	_, _ = a.Feed.IngestPost(c.Request.Context(), &feedv1.IngestPostRequest{
		PostId:        resp.GetId(),
		AuthorId:      resp.GetAuthorId(),
		CreatedAtUnix: resp.GetCreatedAtUnix(),
	})
	c.JSON(http.StatusCreated, postJSON(resp))
}

func (a *API) getPost(c *gin.Context) {
	resp, err := a.Post.Get(c.Request.Context(), &postv1.GetPostRequest{
		Id:       c.Param("id"),
		ViewerId: middleware.IdentityID(c),
	})
	if err != nil {
		writeGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, postJSON(resp))
}

func (a *API) deletePost(c *gin.Context) {
	resp, err := a.Post.Delete(c.Request.Context(), &postv1.DeletePostRequest{
		Id:          c.Param("id"),
		RequesterId: middleware.IdentityID(c),
	})
	if err != nil {
		writeGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": resp.GetDeleted()})
}

func (a *API) likePost(c *gin.Context) {
	resp, err := a.Post.Like(c.Request.Context(), &postv1.LikeRequest{
		PostId:     c.Param("id"),
		IdentityId: middleware.IdentityID(c),
	})
	if err != nil {
		writeGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"like_count": resp.GetLikeCount()})
}

func (a *API) unlikePost(c *gin.Context) {
	resp, err := a.Post.Unlike(c.Request.Context(), &postv1.UnlikeRequest{
		PostId:     c.Param("id"),
		IdentityId: middleware.IdentityID(c),
	})
	if err != nil {
		writeGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"like_count": resp.GetLikeCount()})
}

func (a *API) listAuthorPosts(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	resp, err := a.Post.ListByAuthor(c.Request.Context(), &postv1.ListByAuthorRequest{
		AuthorId: c.Param("id"),
		ViewerId: middleware.IdentityID(c),
		Limit:    int32(limit),
		Cursor:   c.Query("cursor"),
	})
	if err != nil {
		writeGRPCError(c, err)
		return
	}
	posts := make([]gin.H, 0, len(resp.GetPosts()))
	for _, p := range resp.GetPosts() {
		posts = append(posts, postJSON(p))
	}
	c.JSON(http.StatusOK, gin.H{"posts": posts, "next_cursor": resp.GetNextCursor()})
}

func (a *API) follow(c *gin.Context) {
	_, err := a.Social.Follow(c.Request.Context(), &socialv1.FollowRequest{
		FollowerId: middleware.IdentityID(c),
		FolloweeId: c.Param("id"),
	})
	if err != nil {
		writeGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (a *API) unfollow(c *gin.Context) {
	_, err := a.Social.Unfollow(c.Request.Context(), &socialv1.UnfollowRequest{
		FollowerId: middleware.IdentityID(c),
		FolloweeId: c.Param("id"),
	})
	if err != nil {
		writeGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (a *API) listFollowing(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	resp, err := a.Social.ListFollowing(c.Request.Context(), &socialv1.ListEdgesRequest{
		IdentityId: middleware.IdentityID(c),
		Limit:      int32(limit),
		Cursor:     c.Query("cursor"),
	})
	if err != nil {
		writeGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"identity_ids": resp.GetIdentityIds(), "next_cursor": resp.GetNextCursor()})
}

func (a *API) listFollowers(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	resp, err := a.Social.ListFollowers(c.Request.Context(), &socialv1.ListEdgesRequest{
		IdentityId: middleware.IdentityID(c),
		Limit:      int32(limit),
		Cursor:     c.Query("cursor"),
	})
	if err != nil {
		writeGRPCError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"identity_ids": resp.GetIdentityIds(), "next_cursor": resp.GetNextCursor()})
}

func (a *API) homeFeed(c *gin.Context) {
	a.renderFeed(c, true)
}

func (a *API) discoverFeed(c *gin.Context) {
	a.renderFeed(c, false)
}

func (a *API) renderFeed(c *gin.Context, home bool) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	viewer := middleware.IdentityID(c)
	var (
		feedResp *feedv1.FeedResponse
		err      error
	)
	if home {
		feedResp, err = a.Feed.Home(c.Request.Context(), &feedv1.HomeFeedRequest{
			IdentityId: viewer,
			Limit:      int32(limit),
			Cursor:     c.Query("cursor"),
		})
	} else {
		feedResp, err = a.Feed.Discover(c.Request.Context(), &feedv1.DiscoverRequest{
			ViewerId: viewer,
			Limit:    int32(limit),
			Cursor:   c.Query("cursor"),
		})
	}
	if err != nil {
		writeGRPCError(c, err)
		return
	}

	ids := make([]string, 0, len(feedResp.GetItems()))
	for _, it := range feedResp.GetItems() {
		ids = append(ids, it.GetPostId())
	}
	postsResp, err := a.Post.GetBatch(c.Request.Context(), &postv1.GetBatchRequest{Ids: ids, ViewerId: viewer})
	if err != nil {
		writeGRPCError(c, err)
		return
	}
	byID := make(map[string]*postv1.Post, len(postsResp.GetPosts()))
	for _, p := range postsResp.GetPosts() {
		byID[p.GetId()] = p
	}

	authorIDs := make([]string, 0, len(feedResp.GetItems()))
	seen := map[string]struct{}{}
	for _, it := range feedResp.GetItems() {
		if _, ok := seen[it.GetAuthorId()]; ok {
			continue
		}
		seen[it.GetAuthorId()] = struct{}{}
		authorIDs = append(authorIDs, it.GetAuthorId())
	}
	profilesResp, _ := a.Profile.GetBatch(c.Request.Context(), &profilev1.GetBatchRequest{IdentityIds: authorIDs})
	profiles := map[string]gin.H{}
	if profilesResp != nil {
		for _, p := range profilesResp.GetProfiles() {
			profiles[p.GetIdentityId()] = profileJSON(p)
		}
	}

	items := make([]gin.H, 0, len(feedResp.GetItems()))
	for _, it := range feedResp.GetItems() {
		p := byID[it.GetPostId()]
		if p == nil {
			continue
		}
		item := postJSON(p)
		if prof, ok := profiles[p.GetAuthorId()]; ok {
			item["author"] = prof
		} else {
			item["author"] = gin.H{"identity_id": p.GetAuthorId(), "nickname": "anon"}
		}
		items = append(items, item)
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "next_cursor": feedResp.GetNextCursor()})
}

func profileJSON(p *profilev1.Profile) gin.H {
	return gin.H{
		"identity_id":     p.GetIdentityId(),
		"nickname":        p.GetNickname(),
		"bio":             p.GetBio(),
		"avatar_url":      p.GetAvatarUrl(),
		"created_at_unix": p.GetCreatedAtUnix(),
		"updated_at_unix": p.GetUpdatedAtUnix(),
	}
}

func postJSON(p *postv1.Post) gin.H {
	return gin.H{
		"id":              p.GetId(),
		"author_id":       p.GetAuthorId(),
		"body":            p.GetBody(),
		"like_count":      p.GetLikeCount(),
		"created_at_unix": p.GetCreatedAtUnix(),
		"liked_by_viewer": p.GetLikedByViewer(),
	}
}

func writeGRPCError(c *gin.Context, err error) {
	st, ok := status.FromError(err)
	if !ok {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	code := http.StatusBadGateway
	switch st.Code() {
	case codes.InvalidArgument:
		code = http.StatusBadRequest
	case codes.NotFound:
		code = http.StatusNotFound
	case codes.AlreadyExists:
		code = http.StatusConflict
	case codes.PermissionDenied:
		code = http.StatusForbidden
	case codes.Unauthenticated:
		code = http.StatusUnauthorized
	case codes.Unavailable:
		code = http.StatusServiceUnavailable
	}
	c.JSON(code, gin.H{"error": st.Message()})
}
