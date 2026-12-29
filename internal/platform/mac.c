//go:build darwin && cgo

#include "mac.h"

static CFMachPortRef pointerdeck_tap = NULL;
static CFRunLoopSourceRef pointerdeck_src = NULL;
static CFRunLoopRef pointerdeck_loop = NULL;

// pointerdeck_tap_start runs on the thread that will pump the run loop.
int pointerdeck_tap_start(void) {
	CGEventMask mask =
		CGEventMaskBit(kCGEventMouseMoved) |
		CGEventMaskBit(kCGEventLeftMouseDragged) |
		CGEventMaskBit(kCGEventRightMouseDragged) |
		CGEventMaskBit(kCGEventOtherMouseDragged) |
		CGEventMaskBit(kCGEventLeftMouseDown) |
		CGEventMaskBit(kCGEventLeftMouseUp) |
		CGEventMaskBit(kCGEventRightMouseDown) |
		CGEventMaskBit(kCGEventRightMouseUp) |
		CGEventMaskBit(kCGEventOtherMouseDown) |
		CGEventMaskBit(kCGEventOtherMouseUp) |
		CGEventMaskBit(kCGEventScrollWheel) |
		CGEventMaskBit(kCGEventKeyDown) |
		CGEventMaskBit(kCGEventKeyUp) |
		CGEventMaskBit(kCGEventFlagsChanged);

	pointerdeck_tap = CGEventTapCreate(kCGHIDEventTap, kCGHeadInsertEventTap,
		kCGEventTapOptionDefault, mask, pointerdeckTapCallback, NULL);
	if (pointerdeck_tap == NULL) {
		return 0;
	}
	pointerdeck_src = CFMachPortCreateRunLoopSource(kCFAllocatorDefault, pointerdeck_tap, 0);
	pointerdeck_loop = CFRunLoopGetCurrent();
	CFRunLoopAddSource(pointerdeck_loop, pointerdeck_src, kCFRunLoopCommonModes);
	CGEventTapEnable(pointerdeck_tap, true);
	return 1;
}

void pointerdeck_tap_run(void) { CFRunLoopRun(); }

void pointerdeck_tap_reenable(void) {
	if (pointerdeck_tap != NULL) {
		CGEventTapEnable(pointerdeck_tap, true);
	}
}

// pointerdeck_tap_stop may be called from any thread.
void pointerdeck_tap_stop(void) {
	if (pointerdeck_loop != NULL) {
		CFRunLoopStop(pointerdeck_loop);
	}
}

void pointerdeck_tap_close(void) {
	if (pointerdeck_src != NULL) {
		CFRelease(pointerdeck_src);
		pointerdeck_src = NULL;
	}
	if (pointerdeck_tap != NULL) {
		CGEventTapEnable(pointerdeck_tap, false);
		CFRelease(pointerdeck_tap);
		pointerdeck_tap = NULL;
	}
	pointerdeck_loop = NULL;
}

int pointerdeck_trusted(int prompt) {
	CFStringRef keys[] = { kAXTrustedCheckOptionPrompt };
	CFBooleanRef values[] = { prompt ? kCFBooleanTrue : kCFBooleanFalse };
	CFDictionaryRef opts = CFDictionaryCreate(kCFAllocatorDefault,
		(const void **)keys, (const void **)values, 1,
		&kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
	int ok = AXIsProcessTrustedWithOptions(opts) ? 1 : 0;
	CFRelease(opts);
	return ok;
}

void pointerdeck_cursor(double *x, double *y) {
	CGEventRef e = CGEventCreate(NULL);
	CGPoint p = CGEventGetLocation(e);
	CFRelease(e);
	*x = p.x;
	*y = p.y;
}

void pointerdeck_warp(double x, double y) {
	CGWarpMouseCursorPosition(CGPointMake(x, y));
	CGAssociateMouseAndMouseCursorPosition(true);
}

// While grabbing, the pointer is unhooked from the mouse and hidden: the
// hardware keeps reporting deltas but nothing moves on this desktop.
void pointerdeck_grab(int on) {
	if (on) {
		CGDisplayHideCursor(kCGDirectMainDisplay);
		CGAssociateMouseAndMouseCursorPosition(false);
	} else {
		CGAssociateMouseAndMouseCursorPosition(true);
		CGDisplayShowCursor(kCGDirectMainDisplay);
	}
}

// pointerdeck_desktop returns the box around every active display.
void pointerdeck_desktop(double *x, double *y, double *w, double *h) {
	CGDirectDisplayID ids[16];
	uint32_t n = 0;
	if (CGGetActiveDisplayList(16, ids, &n) != kCGErrorSuccess || n == 0) {
		*x = 0; *y = 0; *w = 0; *h = 0;
		return;
	}
	CGRect box = CGDisplayBounds(ids[0]);
	for (uint32_t i = 1; i < n; i++) {
		box = CGRectUnion(box, CGDisplayBounds(ids[i]));
	}
	*x = box.origin.x;
	*y = box.origin.y;
	*w = box.size.width;
	*h = box.size.height;
}

int pointerdeck_displays(unsigned int *ids, int max, unsigned int *n) {
	CGDirectDisplayID lista[16];
	uint32_t achados = 0;
	if (CGGetActiveDisplayList(max > 16 ? 16 : max, lista, &achados) != kCGErrorSuccess) {
		return 0;
	}
	for (uint32_t i = 0; i < achados; i++) {
		ids[i] = (unsigned int)lista[i];
	}
	*n = achados;
	return 1;
}

void pointerdeck_display_bounds(unsigned int id, double *x, double *y, double *w, double *h) {
	CGRect r = CGDisplayBounds((CGDirectDisplayID)id);
	*x = r.origin.x; *y = r.origin.y; *w = r.size.width; *h = r.size.height;
}

static void pointerdeck_post(CGEventRef e, uint64_t flags) {
	if (e == NULL) {
		return;
	}
	CGEventSetFlags(e, (CGEventFlags)flags);
	CGEventPost(kCGHIDEventTap, e);
	CFRelease(e);
}

void pointerdeck_post_move(double x, double y, int dragButton, uint64_t flags) {
	CGEventType type = kCGEventMouseMoved;
	CGMouseButton button = kCGMouseButtonLeft;
	switch (dragButton) {
	case 1: type = kCGEventLeftMouseDragged; button = kCGMouseButtonLeft; break;
	case 2: type = kCGEventOtherMouseDragged; button = kCGMouseButtonCenter; break;
	case 3: type = kCGEventRightMouseDragged; button = kCGMouseButtonRight; break;
	}
	pointerdeck_post(CGEventCreateMouseEvent(NULL, type, CGPointMake(x, y), button), flags);
}

// Buttons arrive numbered the way the wire protocol numbers them: 1 left,
// 2 middle, 3 right, then the side buttons.
void pointerdeck_post_button(int button, int down, double x, double y, int clicks, uint64_t flags) {
	CGEventType type;
	CGMouseButton b;
	switch (button) {
	case 1:
		b = kCGMouseButtonLeft;
		type = down ? kCGEventLeftMouseDown : kCGEventLeftMouseUp;
		break;
	case 3:
		b = kCGMouseButtonRight;
		type = down ? kCGEventRightMouseDown : kCGEventRightMouseUp;
		break;
	case 2:
		b = kCGMouseButtonCenter;
		type = down ? kCGEventOtherMouseDown : kCGEventOtherMouseUp;
		break;
	default:
		b = (CGMouseButton)(button - 1);
		type = down ? kCGEventOtherMouseDown : kCGEventOtherMouseUp;
		break;
	}
	CGEventRef e = CGEventCreateMouseEvent(NULL, type, CGPointMake(x, y), b);
	if (e == NULL) {
		return;
	}
	CGEventSetIntegerValueField(e, kCGMouseEventClickState, clicks);
	pointerdeck_post(e, flags);
}

void pointerdeck_post_scroll(int32_t dy, int32_t dx) {
	pointerdeck_post(CGEventCreateScrollWheelEvent(NULL, kCGScrollEventUnitLine, 2, dy, dx), 0);
}

void pointerdeck_post_key(uint16_t code, int down, uint64_t flags) {
	pointerdeck_post(CGEventCreateKeyboardEvent(NULL, (CGKeyCode)code, down ? true : false), flags);
}
