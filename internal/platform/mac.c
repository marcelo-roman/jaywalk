//go:build darwin && cgo

#include "mac.h"

static CFMachPortRef jaywalk_tap = NULL;
static CFRunLoopSourceRef jaywalk_src = NULL;
static CFRunLoopRef jaywalk_loop = NULL;

// jaywalk_tap_start runs on the thread that will pump the run loop.
int jaywalk_tap_start(void) {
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

	jaywalk_tap = CGEventTapCreate(kCGHIDEventTap, kCGHeadInsertEventTap,
		kCGEventTapOptionDefault, mask, jaywalkTapCallback, NULL);
	if (jaywalk_tap == NULL) {
		return 0;
	}
	jaywalk_src = CFMachPortCreateRunLoopSource(kCFAllocatorDefault, jaywalk_tap, 0);
	jaywalk_loop = CFRunLoopGetCurrent();
	CFRunLoopAddSource(jaywalk_loop, jaywalk_src, kCFRunLoopCommonModes);
	CGEventTapEnable(jaywalk_tap, true);
	return 1;
}

void jaywalk_tap_run(void) { CFRunLoopRun(); }

void jaywalk_tap_reenable(void) {
	if (jaywalk_tap != NULL) {
		CGEventTapEnable(jaywalk_tap, true);
	}
}

// jaywalk_tap_stop may be called from any thread.
void jaywalk_tap_stop(void) {
	if (jaywalk_loop != NULL) {
		CFRunLoopStop(jaywalk_loop);
	}
}

void jaywalk_tap_close(void) {
	if (jaywalk_src != NULL) {
		CFRelease(jaywalk_src);
		jaywalk_src = NULL;
	}
	if (jaywalk_tap != NULL) {
		CGEventTapEnable(jaywalk_tap, false);
		CFRelease(jaywalk_tap);
		jaywalk_tap = NULL;
	}
	jaywalk_loop = NULL;
}

int jaywalk_trusted(int prompt) {
	CFStringRef keys[] = { kAXTrustedCheckOptionPrompt };
	CFBooleanRef values[] = { prompt ? kCFBooleanTrue : kCFBooleanFalse };
	CFDictionaryRef opts = CFDictionaryCreate(kCFAllocatorDefault,
		(const void **)keys, (const void **)values, 1,
		&kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
	int ok = AXIsProcessTrustedWithOptions(opts) ? 1 : 0;
	CFRelease(opts);
	return ok;
}

void jaywalk_cursor(double *x, double *y) {
	CGEventRef e = CGEventCreate(NULL);
	CGPoint p = CGEventGetLocation(e);
	CFRelease(e);
	*x = p.x;
	*y = p.y;
}

void jaywalk_warp(double x, double y) {
	CGWarpMouseCursorPosition(CGPointMake(x, y));
	CGAssociateMouseAndMouseCursorPosition(true);
}

// While grabbing, the pointer is unhooked from the mouse and hidden: the
// hardware keeps reporting deltas but nothing moves on this desktop.
void jaywalk_grab(int on) {
	if (on) {
		CGDisplayHideCursor(kCGDirectMainDisplay);
		CGAssociateMouseAndMouseCursorPosition(false);
	} else {
		CGAssociateMouseAndMouseCursorPosition(true);
		CGDisplayShowCursor(kCGDirectMainDisplay);
	}
}

// jaywalk_desktop returns the box around every active display.
void jaywalk_desktop(double *x, double *y, double *w, double *h) {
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

int jaywalk_displays(unsigned int *ids, int max, unsigned int *n) {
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

void jaywalk_display_bounds(unsigned int id, double *x, double *y, double *w, double *h) {
	CGRect r = CGDisplayBounds((CGDirectDisplayID)id);
	*x = r.origin.x; *y = r.origin.y; *w = r.size.width; *h = r.size.height;
}

static void jaywalk_post(CGEventRef e, uint64_t flags) {
	if (e == NULL) {
		return;
	}
	CGEventSetFlags(e, (CGEventFlags)flags);
	CGEventPost(kCGHIDEventTap, e);
	CFRelease(e);
}

void jaywalk_post_move(double x, double y, int dragButton, uint64_t flags) {
	CGEventType type = kCGEventMouseMoved;
	CGMouseButton button = kCGMouseButtonLeft;
	switch (dragButton) {
	case 1: type = kCGEventLeftMouseDragged; button = kCGMouseButtonLeft; break;
	case 2: type = kCGEventOtherMouseDragged; button = kCGMouseButtonCenter; break;
	case 3: type = kCGEventRightMouseDragged; button = kCGMouseButtonRight; break;
	}
	jaywalk_post(CGEventCreateMouseEvent(NULL, type, CGPointMake(x, y), button), flags);
}

// Buttons arrive numbered the way the wire protocol numbers them: 1 left,
// 2 middle, 3 right, then the side buttons.
void jaywalk_post_button(int button, int down, double x, double y, int clicks, uint64_t flags) {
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
	jaywalk_post(e, flags);
}

void jaywalk_post_scroll(int32_t dy, int32_t dx) {
	jaywalk_post(CGEventCreateScrollWheelEvent(NULL, kCGScrollEventUnitLine, 2, dy, dx), 0);
}

void jaywalk_post_key(uint16_t code, int down, uint64_t flags) {
	jaywalk_post(CGEventCreateKeyboardEvent(NULL, (CGKeyCode)code, down ? true : false), flags);
}
