package main

import "net/http"

func (app * Application) short(w http.ResponseWriter, r *http.Request){}
func (app * Application) getUrl(w http.ResponseWriter, r *http.Request){}
func (app * Application) getStats(w http.ResponseWriter, r *http.Request){}