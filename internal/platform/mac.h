//go:build darwin && cgo

#ifndef POINTERDECK_MAC_H
#define POINTERDECK_MAC_H

#include <stdbool.h>
#include <stdint.h>
#include <ApplicationServices/ApplicationServices.h>

// pointerdeckTapCallback is the Go side of the event tap. cgo defines it.
extern CGEventRef pointerdeckTapCallback(CGEventTapProxy proxy, CGEventType type,
                                  CGEventRef event, void *ctx);

int pointerdeck_tap_start(void);
void pointerdeck_tap_run(void);
void pointerdeck_tap_reenable(void);
void pointerdeck_tap_stop(void);
void pointerdeck_tap_close(void);

int pointerdeck_trusted(int prompt);

void pointerdeck_cursor(double *x, double *y);
void pointerdeck_warp(double x, double y);
void pointerdeck_grab(int on);
void pointerdeck_desktop(double *x, double *y, double *w, double *h);
int pointerdeck_displays(unsigned int *ids, int max, unsigned int *n);
void pointerdeck_display_bounds(unsigned int id, double *x, double *y, double *w, double *h);

void pointerdeck_post_move(double x, double y, int dragButton, uint64_t flags);
void pointerdeck_post_button(int button, int down, double x, double y, int clicks, uint64_t flags);
void pointerdeck_post_scroll(int32_t dy, int32_t dx);
void pointerdeck_post_key(uint16_t code, int down, uint64_t flags);

#endif
