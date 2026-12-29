//go:build darwin && cgo

#ifndef JAYWALK_MAC_H
#define JAYWALK_MAC_H

#include <stdbool.h>
#include <stdint.h>
#include <ApplicationServices/ApplicationServices.h>

// jaywalkTapCallback is the Go side of the event tap. cgo defines it.
extern CGEventRef jaywalkTapCallback(CGEventTapProxy proxy, CGEventType type,
                                  CGEventRef event, void *ctx);

int jaywalk_tap_start(void);
void jaywalk_tap_run(void);
void jaywalk_tap_reenable(void);
void jaywalk_tap_stop(void);
void jaywalk_tap_close(void);

int jaywalk_trusted(int prompt);

void jaywalk_cursor(double *x, double *y);
void jaywalk_warp(double x, double y);
void jaywalk_grab(int on);
void jaywalk_desktop(double *x, double *y, double *w, double *h);
int jaywalk_displays(unsigned int *ids, int max, unsigned int *n);
void jaywalk_display_bounds(unsigned int id, double *x, double *y, double *w, double *h);

void jaywalk_post_move(double x, double y, int dragButton, uint64_t flags);
void jaywalk_post_button(int button, int down, double x, double y, int clicks, uint64_t flags);
void jaywalk_post_scroll(int32_t dy, int32_t dx);
void jaywalk_post_key(uint16_t code, int down, uint64_t flags);

#endif
