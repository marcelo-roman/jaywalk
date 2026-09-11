//go:build darwin && cgo

#ifndef FLIT_MAC_H
#define FLIT_MAC_H

#include <stdbool.h>
#include <stdint.h>
#include <ApplicationServices/ApplicationServices.h>

// flitTapCallback is the Go side of the event tap. cgo defines it.
extern CGEventRef flitTapCallback(CGEventTapProxy proxy, CGEventType type,
                                  CGEventRef event, void *ctx);

int flit_tap_start(void);
void flit_tap_run(void);
void flit_tap_reenable(void);
void flit_tap_stop(void);
void flit_tap_close(void);

int flit_trusted(int prompt);

void flit_cursor(double *x, double *y);
void flit_warp(double x, double y);
void flit_grab(int on);
void flit_desktop(double *x, double *y, double *w, double *h);
int flit_displays(unsigned int *ids, int max, unsigned int *n);
void flit_display_bounds(unsigned int id, double *x, double *y, double *w, double *h);

void flit_post_move(double x, double y, int dragButton, uint64_t flags);
void flit_post_button(int button, int down, double x, double y, int clicks, uint64_t flags);
void flit_post_scroll(int32_t dy, int32_t dx);
void flit_post_key(uint16_t code, int down, uint64_t flags);

#endif
