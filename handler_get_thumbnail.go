package main

import (
	"net/http"

	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerThumbnailGet(w http.ResponseWriter, r *http.Request) {
	videoIDString := r.PathValue("videoID")
	videoID, err := uuid.Parse(videoIDString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid video ID", err)
		return
	}
	videoData, err := cfg.db.GetVideo(videoID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't get video from database", err)
		return
	}
	if videoData.ThumbnailURL == nil {
		respondWithError(w, http.StatusNotFound, "Video doesn't have a thumbnail", nil)
		return
	}
	http.Redirect(w, r, *videoData.ThumbnailURL, http.StatusFound)
}
