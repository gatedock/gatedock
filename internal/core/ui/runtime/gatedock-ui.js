import { jsxs, Fragment, jsx } from "react/jsx-runtime";
import * as React from "react";
import React__default, { useRef, useMemo, useLayoutEffect, useEffect, useCallback, useState, createContext, memo as memo$2, useReducer, useContext, useId, forwardRef, createElement } from "react";
import { unstable_batchedUpdates, createPortal, flushSync } from "react-dom";
function useCombinedRefs() {
  for (var _len = arguments.length, refs = new Array(_len), _key = 0; _key < _len; _key++) {
    refs[_key] = arguments[_key];
  }
  return useMemo(
    () => (node) => {
      refs.forEach((ref) => ref(node));
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    refs
  );
}
const canUseDOM = typeof window !== "undefined" && typeof window.document !== "undefined" && typeof window.document.createElement !== "undefined";
function isWindow(element) {
  const elementString = Object.prototype.toString.call(element);
  return elementString === "[object Window]" || // In Electron context the Window object serializes to [object global]
  elementString === "[object global]";
}
function isNode(node) {
  return "nodeType" in node;
}
function getWindow(target) {
  var _target$ownerDocument, _target$ownerDocument2;
  if (!target) {
    return window;
  }
  if (isWindow(target)) {
    return target;
  }
  if (!isNode(target)) {
    return window;
  }
  return (_target$ownerDocument = (_target$ownerDocument2 = target.ownerDocument) == null ? void 0 : _target$ownerDocument2.defaultView) != null ? _target$ownerDocument : window;
}
function isDocument(node) {
  const {
    Document: Document2
  } = getWindow(node);
  return node instanceof Document2;
}
function isHTMLElement(node) {
  if (isWindow(node)) {
    return false;
  }
  return node instanceof getWindow(node).HTMLElement;
}
function isSVGElement(node) {
  return node instanceof getWindow(node).SVGElement;
}
function getOwnerDocument(target) {
  if (!target) {
    return document;
  }
  if (isWindow(target)) {
    return target.document;
  }
  if (!isNode(target)) {
    return document;
  }
  if (isDocument(target)) {
    return target;
  }
  if (isHTMLElement(target) || isSVGElement(target)) {
    return target.ownerDocument;
  }
  return document;
}
const useIsomorphicLayoutEffect$1 = canUseDOM ? useLayoutEffect : useEffect;
function useEvent(handler) {
  const handlerRef = useRef(handler);
  useIsomorphicLayoutEffect$1(() => {
    handlerRef.current = handler;
  });
  return useCallback(function() {
    for (var _len = arguments.length, args = new Array(_len), _key = 0; _key < _len; _key++) {
      args[_key] = arguments[_key];
    }
    return handlerRef.current == null ? void 0 : handlerRef.current(...args);
  }, []);
}
function useInterval() {
  const intervalRef = useRef(null);
  const set = useCallback((listener, duration) => {
    intervalRef.current = setInterval(listener, duration);
  }, []);
  const clear = useCallback(() => {
    if (intervalRef.current !== null) {
      clearInterval(intervalRef.current);
      intervalRef.current = null;
    }
  }, []);
  return [set, clear];
}
function useLatestValue(value, dependencies) {
  if (dependencies === void 0) {
    dependencies = [value];
  }
  const valueRef = useRef(value);
  useIsomorphicLayoutEffect$1(() => {
    if (valueRef.current !== value) {
      valueRef.current = value;
    }
  }, dependencies);
  return valueRef;
}
function useLazyMemo(callback, dependencies) {
  const valueRef = useRef();
  return useMemo(
    () => {
      const newValue = callback(valueRef.current);
      valueRef.current = newValue;
      return newValue;
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [...dependencies]
  );
}
function useNodeRef(onChange) {
  const onChangeHandler = useEvent(onChange);
  const node = useRef(null);
  const setNodeRef = useCallback(
    (element) => {
      if (element !== node.current) {
        onChangeHandler == null ? void 0 : onChangeHandler(element, node.current);
      }
      node.current = element;
    },
    //eslint-disable-next-line
    []
  );
  return [node, setNodeRef];
}
function usePrevious(value) {
  const ref = useRef();
  useEffect(() => {
    ref.current = value;
  }, [value]);
  return ref.current;
}
let ids = {};
function useUniqueId(prefix, value) {
  return useMemo(() => {
    if (value) {
      return value;
    }
    const id = ids[prefix] == null ? 0 : ids[prefix] + 1;
    ids[prefix] = id;
    return prefix + "-" + id;
  }, [prefix, value]);
}
function createAdjustmentFn(modifier) {
  return function(object) {
    for (var _len = arguments.length, adjustments = new Array(_len > 1 ? _len - 1 : 0), _key = 1; _key < _len; _key++) {
      adjustments[_key - 1] = arguments[_key];
    }
    return adjustments.reduce((accumulator, adjustment) => {
      const entries = Object.entries(adjustment);
      for (const [key, valueAdjustment] of entries) {
        const value = accumulator[key];
        if (value != null) {
          accumulator[key] = value + modifier * valueAdjustment;
        }
      }
      return accumulator;
    }, {
      ...object
    });
  };
}
const add = /* @__PURE__ */ createAdjustmentFn(1);
const subtract = /* @__PURE__ */ createAdjustmentFn(-1);
function hasViewportRelativeCoordinates(event) {
  return "clientX" in event && "clientY" in event;
}
function isKeyboardEvent(event) {
  if (!event) {
    return false;
  }
  const {
    KeyboardEvent
  } = getWindow(event.target);
  return KeyboardEvent && event instanceof KeyboardEvent;
}
function isTouchEvent(event) {
  if (!event) {
    return false;
  }
  const {
    TouchEvent
  } = getWindow(event.target);
  return TouchEvent && event instanceof TouchEvent;
}
function getEventCoordinates(event) {
  if (isTouchEvent(event)) {
    if (event.touches && event.touches.length) {
      const {
        clientX: x,
        clientY: y
      } = event.touches[0];
      return {
        x,
        y
      };
    } else if (event.changedTouches && event.changedTouches.length) {
      const {
        clientX: x,
        clientY: y
      } = event.changedTouches[0];
      return {
        x,
        y
      };
    }
  }
  if (hasViewportRelativeCoordinates(event)) {
    return {
      x: event.clientX,
      y: event.clientY
    };
  }
  return null;
}
const CSS$1 = /* @__PURE__ */ Object.freeze({
  Translate: {
    toString(transform) {
      if (!transform) {
        return;
      }
      const {
        x,
        y
      } = transform;
      return "translate3d(" + (x ? Math.round(x) : 0) + "px, " + (y ? Math.round(y) : 0) + "px, 0)";
    }
  },
  Scale: {
    toString(transform) {
      if (!transform) {
        return;
      }
      const {
        scaleX,
        scaleY
      } = transform;
      return "scaleX(" + scaleX + ") scaleY(" + scaleY + ")";
    }
  },
  Transform: {
    toString(transform) {
      if (!transform) {
        return;
      }
      return [CSS$1.Translate.toString(transform), CSS$1.Scale.toString(transform)].join(" ");
    }
  },
  Transition: {
    toString(_ref) {
      let {
        property,
        duration,
        easing
      } = _ref;
      return property + " " + duration + "ms " + easing;
    }
  }
});
const SELECTOR = "a,frame,iframe,input:not([type=hidden]):not(:disabled),select:not(:disabled),textarea:not(:disabled),button:not(:disabled),*[tabindex]";
function findFirstFocusableNode(element) {
  if (element.matches(SELECTOR)) {
    return element;
  }
  return element.querySelector(SELECTOR);
}
const hiddenStyles = {
  display: "none"
};
function HiddenText(_ref) {
  let {
    id,
    value
  } = _ref;
  return React__default.createElement("div", {
    id,
    style: hiddenStyles
  }, value);
}
function LiveRegion(_ref) {
  let {
    id,
    announcement,
    ariaLiveType = "assertive"
  } = _ref;
  const visuallyHidden = {
    position: "fixed",
    top: 0,
    left: 0,
    width: 1,
    height: 1,
    margin: -1,
    border: 0,
    padding: 0,
    overflow: "hidden",
    clip: "rect(0 0 0 0)",
    clipPath: "inset(100%)",
    whiteSpace: "nowrap"
  };
  return React__default.createElement("div", {
    id,
    style: visuallyHidden,
    role: "status",
    "aria-live": ariaLiveType,
    "aria-atomic": true
  }, announcement);
}
function useAnnouncement() {
  const [announcement, setAnnouncement] = useState("");
  const announce = useCallback((value) => {
    if (value != null) {
      setAnnouncement(value);
    }
  }, []);
  return {
    announce,
    announcement
  };
}
const DndMonitorContext = /* @__PURE__ */ createContext(null);
function useDndMonitor(listener) {
  const registerListener = useContext(DndMonitorContext);
  useEffect(() => {
    if (!registerListener) {
      throw new Error("useDndMonitor must be used within a children of <DndContext>");
    }
    const unsubscribe = registerListener(listener);
    return unsubscribe;
  }, [listener, registerListener]);
}
function useDndMonitorProvider() {
  const [listeners] = useState(() => /* @__PURE__ */ new Set());
  const registerListener = useCallback((listener) => {
    listeners.add(listener);
    return () => listeners.delete(listener);
  }, [listeners]);
  const dispatch = useCallback((_ref) => {
    let {
      type,
      event
    } = _ref;
    listeners.forEach((listener) => {
      var _listener$type;
      return (_listener$type = listener[type]) == null ? void 0 : _listener$type.call(listener, event);
    });
  }, [listeners]);
  return [dispatch, registerListener];
}
const defaultScreenReaderInstructions = {
  draggable: "\n    To pick up a draggable item, press the space bar.\n    While dragging, use the arrow keys to move the item.\n    Press space again to drop the item in its new position, or press escape to cancel.\n  "
};
const defaultAnnouncements = {
  onDragStart(_ref) {
    let {
      active
    } = _ref;
    return "Picked up draggable item " + active.id + ".";
  },
  onDragOver(_ref2) {
    let {
      active,
      over
    } = _ref2;
    if (over) {
      return "Draggable item " + active.id + " was moved over droppable area " + over.id + ".";
    }
    return "Draggable item " + active.id + " is no longer over a droppable area.";
  },
  onDragEnd(_ref3) {
    let {
      active,
      over
    } = _ref3;
    if (over) {
      return "Draggable item " + active.id + " was dropped over droppable area " + over.id;
    }
    return "Draggable item " + active.id + " was dropped.";
  },
  onDragCancel(_ref4) {
    let {
      active
    } = _ref4;
    return "Dragging was cancelled. Draggable item " + active.id + " was dropped.";
  }
};
function Accessibility(_ref) {
  let {
    announcements = defaultAnnouncements,
    container,
    hiddenTextDescribedById,
    screenReaderInstructions = defaultScreenReaderInstructions
  } = _ref;
  const {
    announce,
    announcement
  } = useAnnouncement();
  const liveRegionId = useUniqueId("DndLiveRegion");
  const [mounted, setMounted] = useState(false);
  useEffect(() => {
    setMounted(true);
  }, []);
  useDndMonitor(useMemo(() => ({
    onDragStart(_ref2) {
      let {
        active
      } = _ref2;
      announce(announcements.onDragStart({
        active
      }));
    },
    onDragMove(_ref3) {
      let {
        active,
        over
      } = _ref3;
      if (announcements.onDragMove) {
        announce(announcements.onDragMove({
          active,
          over
        }));
      }
    },
    onDragOver(_ref4) {
      let {
        active,
        over
      } = _ref4;
      announce(announcements.onDragOver({
        active,
        over
      }));
    },
    onDragEnd(_ref5) {
      let {
        active,
        over
      } = _ref5;
      announce(announcements.onDragEnd({
        active,
        over
      }));
    },
    onDragCancel(_ref6) {
      let {
        active,
        over
      } = _ref6;
      announce(announcements.onDragCancel({
        active,
        over
      }));
    }
  }), [announce, announcements]));
  if (!mounted) {
    return null;
  }
  const markup = React__default.createElement(React__default.Fragment, null, React__default.createElement(HiddenText, {
    id: hiddenTextDescribedById,
    value: screenReaderInstructions.draggable
  }), React__default.createElement(LiveRegion, {
    id: liveRegionId,
    announcement
  }));
  return container ? createPortal(markup, container) : markup;
}
var Action;
(function(Action2) {
  Action2["DragStart"] = "dragStart";
  Action2["DragMove"] = "dragMove";
  Action2["DragEnd"] = "dragEnd";
  Action2["DragCancel"] = "dragCancel";
  Action2["DragOver"] = "dragOver";
  Action2["RegisterDroppable"] = "registerDroppable";
  Action2["SetDroppableDisabled"] = "setDroppableDisabled";
  Action2["UnregisterDroppable"] = "unregisterDroppable";
})(Action || (Action = {}));
function noop() {
}
function useSensor(sensor, options) {
  return useMemo(
    () => ({
      sensor,
      options: options != null ? options : {}
    }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [sensor, options]
  );
}
function useSensors() {
  for (var _len = arguments.length, sensors = new Array(_len), _key = 0; _key < _len; _key++) {
    sensors[_key] = arguments[_key];
  }
  return useMemo(
    () => [...sensors].filter((sensor) => sensor != null),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [...sensors]
  );
}
const defaultCoordinates = /* @__PURE__ */ Object.freeze({
  x: 0,
  y: 0
});
function distanceBetween(p1, p2) {
  return Math.sqrt(Math.pow(p1.x - p2.x, 2) + Math.pow(p1.y - p2.y, 2));
}
function sortCollisionsAsc(_ref, _ref2) {
  let {
    data: {
      value: a
    }
  } = _ref;
  let {
    data: {
      value: b
    }
  } = _ref2;
  return a - b;
}
function sortCollisionsDesc(_ref3, _ref4) {
  let {
    data: {
      value: a
    }
  } = _ref3;
  let {
    data: {
      value: b
    }
  } = _ref4;
  return b - a;
}
function getFirstCollision(collisions, property) {
  if (!collisions || collisions.length === 0) {
    return null;
  }
  const [firstCollision] = collisions;
  return firstCollision[property];
}
function centerOfRectangle(rect, left, top) {
  if (left === void 0) {
    left = rect.left;
  }
  if (top === void 0) {
    top = rect.top;
  }
  return {
    x: left + rect.width * 0.5,
    y: top + rect.height * 0.5
  };
}
const closestCenter = (_ref) => {
  let {
    collisionRect,
    droppableRects,
    droppableContainers
  } = _ref;
  const centerRect = centerOfRectangle(collisionRect, collisionRect.left, collisionRect.top);
  const collisions = [];
  for (const droppableContainer of droppableContainers) {
    const {
      id
    } = droppableContainer;
    const rect = droppableRects.get(id);
    if (rect) {
      const distBetween = distanceBetween(centerOfRectangle(rect), centerRect);
      collisions.push({
        id,
        data: {
          droppableContainer,
          value: distBetween
        }
      });
    }
  }
  return collisions.sort(sortCollisionsAsc);
};
function getIntersectionRatio(entry, target) {
  const top = Math.max(target.top, entry.top);
  const left = Math.max(target.left, entry.left);
  const right = Math.min(target.left + target.width, entry.left + entry.width);
  const bottom = Math.min(target.top + target.height, entry.top + entry.height);
  const width = right - left;
  const height = bottom - top;
  if (left < right && top < bottom) {
    const targetArea = target.width * target.height;
    const entryArea = entry.width * entry.height;
    const intersectionArea = width * height;
    const intersectionRatio = intersectionArea / (targetArea + entryArea - intersectionArea);
    return Number(intersectionRatio.toFixed(4));
  }
  return 0;
}
const rectIntersection = (_ref) => {
  let {
    collisionRect,
    droppableRects,
    droppableContainers
  } = _ref;
  const collisions = [];
  for (const droppableContainer of droppableContainers) {
    const {
      id
    } = droppableContainer;
    const rect = droppableRects.get(id);
    if (rect) {
      const intersectionRatio = getIntersectionRatio(rect, collisionRect);
      if (intersectionRatio > 0) {
        collisions.push({
          id,
          data: {
            droppableContainer,
            value: intersectionRatio
          }
        });
      }
    }
  }
  return collisions.sort(sortCollisionsDesc);
};
function adjustScale(transform, rect1, rect2) {
  return {
    ...transform,
    scaleX: rect1 && rect2 ? rect1.width / rect2.width : 1,
    scaleY: rect1 && rect2 ? rect1.height / rect2.height : 1
  };
}
function getRectDelta(rect1, rect2) {
  return rect1 && rect2 ? {
    x: rect1.left - rect2.left,
    y: rect1.top - rect2.top
  } : defaultCoordinates;
}
function createRectAdjustmentFn(modifier) {
  return function adjustClientRect(rect) {
    for (var _len = arguments.length, adjustments = new Array(_len > 1 ? _len - 1 : 0), _key = 1; _key < _len; _key++) {
      adjustments[_key - 1] = arguments[_key];
    }
    return adjustments.reduce((acc, adjustment) => ({
      ...acc,
      top: acc.top + modifier * adjustment.y,
      bottom: acc.bottom + modifier * adjustment.y,
      left: acc.left + modifier * adjustment.x,
      right: acc.right + modifier * adjustment.x
    }), {
      ...rect
    });
  };
}
const getAdjustedRect = /* @__PURE__ */ createRectAdjustmentFn(1);
function parseTransform(transform) {
  if (transform.startsWith("matrix3d(")) {
    const transformArray = transform.slice(9, -1).split(/, /);
    return {
      x: +transformArray[12],
      y: +transformArray[13],
      scaleX: +transformArray[0],
      scaleY: +transformArray[5]
    };
  } else if (transform.startsWith("matrix(")) {
    const transformArray = transform.slice(7, -1).split(/, /);
    return {
      x: +transformArray[4],
      y: +transformArray[5],
      scaleX: +transformArray[0],
      scaleY: +transformArray[3]
    };
  }
  return null;
}
function inverseTransform(rect, transform, transformOrigin) {
  const parsedTransform = parseTransform(transform);
  if (!parsedTransform) {
    return rect;
  }
  const {
    scaleX,
    scaleY,
    x: translateX,
    y: translateY
  } = parsedTransform;
  const x = rect.left - translateX - (1 - scaleX) * parseFloat(transformOrigin);
  const y = rect.top - translateY - (1 - scaleY) * parseFloat(transformOrigin.slice(transformOrigin.indexOf(" ") + 1));
  const w = scaleX ? rect.width / scaleX : rect.width;
  const h = scaleY ? rect.height / scaleY : rect.height;
  return {
    width: w,
    height: h,
    top: y,
    right: x + w,
    bottom: y + h,
    left: x
  };
}
const defaultOptions = {
  ignoreTransform: false
};
function getClientRect(element, options) {
  if (options === void 0) {
    options = defaultOptions;
  }
  let rect = element.getBoundingClientRect();
  if (options.ignoreTransform) {
    const {
      transform,
      transformOrigin
    } = getWindow(element).getComputedStyle(element);
    if (transform) {
      rect = inverseTransform(rect, transform, transformOrigin);
    }
  }
  const {
    top,
    left,
    width,
    height,
    bottom,
    right
  } = rect;
  return {
    top,
    left,
    width,
    height,
    bottom,
    right
  };
}
function getTransformAgnosticClientRect(element) {
  return getClientRect(element, {
    ignoreTransform: true
  });
}
function getWindowClientRect(element) {
  const width = element.innerWidth;
  const height = element.innerHeight;
  return {
    top: 0,
    left: 0,
    right: width,
    bottom: height,
    width,
    height
  };
}
function isFixed(node, computedStyle) {
  if (computedStyle === void 0) {
    computedStyle = getWindow(node).getComputedStyle(node);
  }
  return computedStyle.position === "fixed";
}
function isScrollable(element, computedStyle) {
  if (computedStyle === void 0) {
    computedStyle = getWindow(element).getComputedStyle(element);
  }
  const overflowRegex = /(auto|scroll|overlay)/;
  const properties2 = ["overflow", "overflowX", "overflowY"];
  return properties2.some((property) => {
    const value = computedStyle[property];
    return typeof value === "string" ? overflowRegex.test(value) : false;
  });
}
function getScrollableAncestors(element, limit) {
  const scrollParents = [];
  function findScrollableAncestors(node) {
    if (limit != null && scrollParents.length >= limit) {
      return scrollParents;
    }
    if (!node) {
      return scrollParents;
    }
    if (isDocument(node) && node.scrollingElement != null && !scrollParents.includes(node.scrollingElement)) {
      scrollParents.push(node.scrollingElement);
      return scrollParents;
    }
    if (!isHTMLElement(node) || isSVGElement(node)) {
      return scrollParents;
    }
    if (scrollParents.includes(node)) {
      return scrollParents;
    }
    const computedStyle = getWindow(element).getComputedStyle(node);
    if (node !== element) {
      if (isScrollable(node, computedStyle)) {
        scrollParents.push(node);
      }
    }
    if (isFixed(node, computedStyle)) {
      return scrollParents;
    }
    return findScrollableAncestors(node.parentNode);
  }
  if (!element) {
    return scrollParents;
  }
  return findScrollableAncestors(element);
}
function getFirstScrollableAncestor(node) {
  const [firstScrollableAncestor] = getScrollableAncestors(node, 1);
  return firstScrollableAncestor != null ? firstScrollableAncestor : null;
}
function getScrollableElement(element) {
  if (!canUseDOM || !element) {
    return null;
  }
  if (isWindow(element)) {
    return element;
  }
  if (!isNode(element)) {
    return null;
  }
  if (isDocument(element) || element === getOwnerDocument(element).scrollingElement) {
    return window;
  }
  if (isHTMLElement(element)) {
    return element;
  }
  return null;
}
function getScrollXCoordinate(element) {
  if (isWindow(element)) {
    return element.scrollX;
  }
  return element.scrollLeft;
}
function getScrollYCoordinate(element) {
  if (isWindow(element)) {
    return element.scrollY;
  }
  return element.scrollTop;
}
function getScrollCoordinates(element) {
  return {
    x: getScrollXCoordinate(element),
    y: getScrollYCoordinate(element)
  };
}
var Direction;
(function(Direction2) {
  Direction2[Direction2["Forward"] = 1] = "Forward";
  Direction2[Direction2["Backward"] = -1] = "Backward";
})(Direction || (Direction = {}));
function isDocumentScrollingElement(element) {
  if (!canUseDOM || !element) {
    return false;
  }
  return element === document.scrollingElement;
}
function getScrollPosition(scrollingContainer) {
  const minScroll = {
    x: 0,
    y: 0
  };
  const dimensions = isDocumentScrollingElement(scrollingContainer) ? {
    height: window.innerHeight,
    width: window.innerWidth
  } : {
    height: scrollingContainer.clientHeight,
    width: scrollingContainer.clientWidth
  };
  const maxScroll = {
    x: scrollingContainer.scrollWidth - dimensions.width,
    y: scrollingContainer.scrollHeight - dimensions.height
  };
  const isTop = scrollingContainer.scrollTop <= minScroll.y;
  const isLeft = scrollingContainer.scrollLeft <= minScroll.x;
  const isBottom = scrollingContainer.scrollTop >= maxScroll.y;
  const isRight = scrollingContainer.scrollLeft >= maxScroll.x;
  return {
    isTop,
    isLeft,
    isBottom,
    isRight,
    maxScroll,
    minScroll
  };
}
const defaultThreshold = {
  x: 0.2,
  y: 0.2
};
function getScrollDirectionAndSpeed(scrollContainer, scrollContainerRect, _ref, acceleration, thresholdPercentage) {
  let {
    top,
    left,
    right,
    bottom
  } = _ref;
  if (acceleration === void 0) {
    acceleration = 10;
  }
  if (thresholdPercentage === void 0) {
    thresholdPercentage = defaultThreshold;
  }
  const {
    isTop,
    isBottom,
    isLeft,
    isRight
  } = getScrollPosition(scrollContainer);
  const direction = {
    x: 0,
    y: 0
  };
  const speed = {
    x: 0,
    y: 0
  };
  const threshold = {
    height: scrollContainerRect.height * thresholdPercentage.y,
    width: scrollContainerRect.width * thresholdPercentage.x
  };
  if (!isTop && top <= scrollContainerRect.top + threshold.height) {
    direction.y = Direction.Backward;
    speed.y = acceleration * Math.abs((scrollContainerRect.top + threshold.height - top) / threshold.height);
  } else if (!isBottom && bottom >= scrollContainerRect.bottom - threshold.height) {
    direction.y = Direction.Forward;
    speed.y = acceleration * Math.abs((scrollContainerRect.bottom - threshold.height - bottom) / threshold.height);
  }
  if (!isRight && right >= scrollContainerRect.right - threshold.width) {
    direction.x = Direction.Forward;
    speed.x = acceleration * Math.abs((scrollContainerRect.right - threshold.width - right) / threshold.width);
  } else if (!isLeft && left <= scrollContainerRect.left + threshold.width) {
    direction.x = Direction.Backward;
    speed.x = acceleration * Math.abs((scrollContainerRect.left + threshold.width - left) / threshold.width);
  }
  return {
    direction,
    speed
  };
}
function getScrollElementRect(element) {
  if (element === document.scrollingElement) {
    const {
      innerWidth,
      innerHeight
    } = window;
    return {
      top: 0,
      left: 0,
      right: innerWidth,
      bottom: innerHeight,
      width: innerWidth,
      height: innerHeight
    };
  }
  const {
    top,
    left,
    right,
    bottom
  } = element.getBoundingClientRect();
  return {
    top,
    left,
    right,
    bottom,
    width: element.clientWidth,
    height: element.clientHeight
  };
}
function getScrollOffsets(scrollableAncestors) {
  return scrollableAncestors.reduce((acc, node) => {
    return add(acc, getScrollCoordinates(node));
  }, defaultCoordinates);
}
function getScrollXOffset(scrollableAncestors) {
  return scrollableAncestors.reduce((acc, node) => {
    return acc + getScrollXCoordinate(node);
  }, 0);
}
function getScrollYOffset(scrollableAncestors) {
  return scrollableAncestors.reduce((acc, node) => {
    return acc + getScrollYCoordinate(node);
  }, 0);
}
function scrollIntoViewIfNeeded(element, measure) {
  if (measure === void 0) {
    measure = getClientRect;
  }
  if (!element) {
    return;
  }
  const {
    top,
    left,
    bottom,
    right
  } = measure(element);
  const firstScrollableAncestor = getFirstScrollableAncestor(element);
  if (!firstScrollableAncestor) {
    return;
  }
  if (bottom <= 0 || right <= 0 || top >= window.innerHeight || left >= window.innerWidth) {
    element.scrollIntoView({
      block: "center",
      inline: "center"
    });
  }
}
const properties = [["x", ["left", "right"], getScrollXOffset], ["y", ["top", "bottom"], getScrollYOffset]];
class Rect {
  constructor(rect, element) {
    this.rect = void 0;
    this.width = void 0;
    this.height = void 0;
    this.top = void 0;
    this.bottom = void 0;
    this.right = void 0;
    this.left = void 0;
    const scrollableAncestors = getScrollableAncestors(element);
    const scrollOffsets = getScrollOffsets(scrollableAncestors);
    this.rect = {
      ...rect
    };
    this.width = rect.width;
    this.height = rect.height;
    for (const [axis, keys, getScrollOffset] of properties) {
      for (const key of keys) {
        Object.defineProperty(this, key, {
          get: () => {
            const currentOffsets = getScrollOffset(scrollableAncestors);
            const scrollOffsetsDeltla = scrollOffsets[axis] - currentOffsets;
            return this.rect[key] + scrollOffsetsDeltla;
          },
          enumerable: true
        });
      }
    }
    Object.defineProperty(this, "rect", {
      enumerable: false
    });
  }
}
class Listeners {
  constructor(target) {
    this.target = void 0;
    this.listeners = [];
    this.removeAll = () => {
      this.listeners.forEach((listener) => {
        var _this$target;
        return (_this$target = this.target) == null ? void 0 : _this$target.removeEventListener(...listener);
      });
    };
    this.target = target;
  }
  add(eventName, handler, options) {
    var _this$target2;
    (_this$target2 = this.target) == null ? void 0 : _this$target2.addEventListener(eventName, handler, options);
    this.listeners.push([eventName, handler, options]);
  }
}
function getEventListenerTarget(target) {
  const {
    EventTarget
  } = getWindow(target);
  return target instanceof EventTarget ? target : getOwnerDocument(target);
}
function hasExceededDistance(delta, measurement) {
  const dx = Math.abs(delta.x);
  const dy = Math.abs(delta.y);
  if (typeof measurement === "number") {
    return Math.sqrt(dx ** 2 + dy ** 2) > measurement;
  }
  if ("x" in measurement && "y" in measurement) {
    return dx > measurement.x && dy > measurement.y;
  }
  if ("x" in measurement) {
    return dx > measurement.x;
  }
  if ("y" in measurement) {
    return dy > measurement.y;
  }
  return false;
}
var EventName;
(function(EventName2) {
  EventName2["Click"] = "click";
  EventName2["DragStart"] = "dragstart";
  EventName2["Keydown"] = "keydown";
  EventName2["ContextMenu"] = "contextmenu";
  EventName2["Resize"] = "resize";
  EventName2["SelectionChange"] = "selectionchange";
  EventName2["VisibilityChange"] = "visibilitychange";
})(EventName || (EventName = {}));
function preventDefault(event) {
  event.preventDefault();
}
function stopPropagation(event) {
  event.stopPropagation();
}
var KeyboardCode;
(function(KeyboardCode2) {
  KeyboardCode2["Space"] = "Space";
  KeyboardCode2["Down"] = "ArrowDown";
  KeyboardCode2["Right"] = "ArrowRight";
  KeyboardCode2["Left"] = "ArrowLeft";
  KeyboardCode2["Up"] = "ArrowUp";
  KeyboardCode2["Esc"] = "Escape";
  KeyboardCode2["Enter"] = "Enter";
  KeyboardCode2["Tab"] = "Tab";
})(KeyboardCode || (KeyboardCode = {}));
const defaultKeyboardCodes = {
  start: [KeyboardCode.Space, KeyboardCode.Enter],
  cancel: [KeyboardCode.Esc],
  end: [KeyboardCode.Space, KeyboardCode.Enter, KeyboardCode.Tab]
};
const defaultKeyboardCoordinateGetter = (event, _ref) => {
  let {
    currentCoordinates
  } = _ref;
  switch (event.code) {
    case KeyboardCode.Right:
      return {
        ...currentCoordinates,
        x: currentCoordinates.x + 25
      };
    case KeyboardCode.Left:
      return {
        ...currentCoordinates,
        x: currentCoordinates.x - 25
      };
    case KeyboardCode.Down:
      return {
        ...currentCoordinates,
        y: currentCoordinates.y + 25
      };
    case KeyboardCode.Up:
      return {
        ...currentCoordinates,
        y: currentCoordinates.y - 25
      };
  }
  return void 0;
};
class KeyboardSensor {
  constructor(props) {
    this.props = void 0;
    this.autoScrollEnabled = false;
    this.referenceCoordinates = void 0;
    this.listeners = void 0;
    this.windowListeners = void 0;
    this.props = props;
    const {
      event: {
        target
      }
    } = props;
    this.props = props;
    this.listeners = new Listeners(getOwnerDocument(target));
    this.windowListeners = new Listeners(getWindow(target));
    this.handleKeyDown = this.handleKeyDown.bind(this);
    this.handleCancel = this.handleCancel.bind(this);
    this.attach();
  }
  attach() {
    this.handleStart();
    this.windowListeners.add(EventName.Resize, this.handleCancel);
    this.windowListeners.add(EventName.VisibilityChange, this.handleCancel);
    setTimeout(() => this.listeners.add(EventName.Keydown, this.handleKeyDown));
  }
  handleStart() {
    const {
      activeNode,
      onStart
    } = this.props;
    const node = activeNode.node.current;
    if (node) {
      scrollIntoViewIfNeeded(node);
    }
    onStart(defaultCoordinates);
  }
  handleKeyDown(event) {
    if (isKeyboardEvent(event)) {
      const {
        active,
        context,
        options
      } = this.props;
      const {
        keyboardCodes = defaultKeyboardCodes,
        coordinateGetter = defaultKeyboardCoordinateGetter,
        scrollBehavior = "smooth"
      } = options;
      const {
        code
      } = event;
      if (keyboardCodes.end.includes(code)) {
        this.handleEnd(event);
        return;
      }
      if (keyboardCodes.cancel.includes(code)) {
        this.handleCancel(event);
        return;
      }
      const {
        collisionRect
      } = context.current;
      const currentCoordinates = collisionRect ? {
        x: collisionRect.left,
        y: collisionRect.top
      } : defaultCoordinates;
      if (!this.referenceCoordinates) {
        this.referenceCoordinates = currentCoordinates;
      }
      const newCoordinates = coordinateGetter(event, {
        active,
        context: context.current,
        currentCoordinates
      });
      if (newCoordinates) {
        const coordinatesDelta = subtract(newCoordinates, currentCoordinates);
        const scrollDelta = {
          x: 0,
          y: 0
        };
        const {
          scrollableAncestors
        } = context.current;
        for (const scrollContainer of scrollableAncestors) {
          const direction = event.code;
          const {
            isTop,
            isRight,
            isLeft,
            isBottom,
            maxScroll,
            minScroll
          } = getScrollPosition(scrollContainer);
          const scrollElementRect = getScrollElementRect(scrollContainer);
          const clampedCoordinates = {
            x: Math.min(direction === KeyboardCode.Right ? scrollElementRect.right - scrollElementRect.width / 2 : scrollElementRect.right, Math.max(direction === KeyboardCode.Right ? scrollElementRect.left : scrollElementRect.left + scrollElementRect.width / 2, newCoordinates.x)),
            y: Math.min(direction === KeyboardCode.Down ? scrollElementRect.bottom - scrollElementRect.height / 2 : scrollElementRect.bottom, Math.max(direction === KeyboardCode.Down ? scrollElementRect.top : scrollElementRect.top + scrollElementRect.height / 2, newCoordinates.y))
          };
          const canScrollX = direction === KeyboardCode.Right && !isRight || direction === KeyboardCode.Left && !isLeft;
          const canScrollY = direction === KeyboardCode.Down && !isBottom || direction === KeyboardCode.Up && !isTop;
          if (canScrollX && clampedCoordinates.x !== newCoordinates.x) {
            const newScrollCoordinates = scrollContainer.scrollLeft + coordinatesDelta.x;
            const canScrollToNewCoordinates = direction === KeyboardCode.Right && newScrollCoordinates <= maxScroll.x || direction === KeyboardCode.Left && newScrollCoordinates >= minScroll.x;
            if (canScrollToNewCoordinates && !coordinatesDelta.y) {
              scrollContainer.scrollTo({
                left: newScrollCoordinates,
                behavior: scrollBehavior
              });
              return;
            }
            if (canScrollToNewCoordinates) {
              scrollDelta.x = scrollContainer.scrollLeft - newScrollCoordinates;
            } else {
              scrollDelta.x = direction === KeyboardCode.Right ? scrollContainer.scrollLeft - maxScroll.x : scrollContainer.scrollLeft - minScroll.x;
            }
            if (scrollDelta.x) {
              scrollContainer.scrollBy({
                left: -scrollDelta.x,
                behavior: scrollBehavior
              });
            }
            break;
          } else if (canScrollY && clampedCoordinates.y !== newCoordinates.y) {
            const newScrollCoordinates = scrollContainer.scrollTop + coordinatesDelta.y;
            const canScrollToNewCoordinates = direction === KeyboardCode.Down && newScrollCoordinates <= maxScroll.y || direction === KeyboardCode.Up && newScrollCoordinates >= minScroll.y;
            if (canScrollToNewCoordinates && !coordinatesDelta.x) {
              scrollContainer.scrollTo({
                top: newScrollCoordinates,
                behavior: scrollBehavior
              });
              return;
            }
            if (canScrollToNewCoordinates) {
              scrollDelta.y = scrollContainer.scrollTop - newScrollCoordinates;
            } else {
              scrollDelta.y = direction === KeyboardCode.Down ? scrollContainer.scrollTop - maxScroll.y : scrollContainer.scrollTop - minScroll.y;
            }
            if (scrollDelta.y) {
              scrollContainer.scrollBy({
                top: -scrollDelta.y,
                behavior: scrollBehavior
              });
            }
            break;
          }
        }
        this.handleMove(event, add(subtract(newCoordinates, this.referenceCoordinates), scrollDelta));
      }
    }
  }
  handleMove(event, coordinates) {
    const {
      onMove
    } = this.props;
    event.preventDefault();
    onMove(coordinates);
  }
  handleEnd(event) {
    const {
      onEnd
    } = this.props;
    event.preventDefault();
    this.detach();
    onEnd();
  }
  handleCancel(event) {
    const {
      onCancel
    } = this.props;
    event.preventDefault();
    this.detach();
    onCancel();
  }
  detach() {
    this.listeners.removeAll();
    this.windowListeners.removeAll();
  }
}
KeyboardSensor.activators = [{
  eventName: "onKeyDown",
  handler: (event, _ref, _ref2) => {
    let {
      keyboardCodes = defaultKeyboardCodes,
      onActivation
    } = _ref;
    let {
      active
    } = _ref2;
    const {
      code
    } = event.nativeEvent;
    if (keyboardCodes.start.includes(code)) {
      const activator = active.activatorNode.current;
      if (activator && event.target !== activator) {
        return false;
      }
      event.preventDefault();
      onActivation == null ? void 0 : onActivation({
        event: event.nativeEvent
      });
      return true;
    }
    return false;
  }
}];
function isDistanceConstraint(constraint) {
  return Boolean(constraint && "distance" in constraint);
}
function isDelayConstraint(constraint) {
  return Boolean(constraint && "delay" in constraint);
}
class AbstractPointerSensor {
  constructor(props, events2, listenerTarget) {
    var _getEventCoordinates;
    if (listenerTarget === void 0) {
      listenerTarget = getEventListenerTarget(props.event.target);
    }
    this.props = void 0;
    this.events = void 0;
    this.autoScrollEnabled = true;
    this.document = void 0;
    this.activated = false;
    this.initialCoordinates = void 0;
    this.timeoutId = null;
    this.listeners = void 0;
    this.documentListeners = void 0;
    this.windowListeners = void 0;
    this.props = props;
    this.events = events2;
    const {
      event
    } = props;
    const {
      target
    } = event;
    this.props = props;
    this.events = events2;
    this.document = getOwnerDocument(target);
    this.documentListeners = new Listeners(this.document);
    this.listeners = new Listeners(listenerTarget);
    this.windowListeners = new Listeners(getWindow(target));
    this.initialCoordinates = (_getEventCoordinates = getEventCoordinates(event)) != null ? _getEventCoordinates : defaultCoordinates;
    this.handleStart = this.handleStart.bind(this);
    this.handleMove = this.handleMove.bind(this);
    this.handleEnd = this.handleEnd.bind(this);
    this.handleCancel = this.handleCancel.bind(this);
    this.handleKeydown = this.handleKeydown.bind(this);
    this.removeTextSelection = this.removeTextSelection.bind(this);
    this.attach();
  }
  attach() {
    const {
      events: events2,
      props: {
        options: {
          activationConstraint,
          bypassActivationConstraint
        }
      }
    } = this;
    this.listeners.add(events2.move.name, this.handleMove, {
      passive: false
    });
    this.listeners.add(events2.end.name, this.handleEnd);
    if (events2.cancel) {
      this.listeners.add(events2.cancel.name, this.handleCancel);
    }
    this.windowListeners.add(EventName.Resize, this.handleCancel);
    this.windowListeners.add(EventName.DragStart, preventDefault);
    this.windowListeners.add(EventName.VisibilityChange, this.handleCancel);
    this.windowListeners.add(EventName.ContextMenu, preventDefault);
    this.documentListeners.add(EventName.Keydown, this.handleKeydown);
    if (activationConstraint) {
      if (bypassActivationConstraint != null && bypassActivationConstraint({
        event: this.props.event,
        activeNode: this.props.activeNode,
        options: this.props.options
      })) {
        return this.handleStart();
      }
      if (isDelayConstraint(activationConstraint)) {
        this.timeoutId = setTimeout(this.handleStart, activationConstraint.delay);
        this.handlePending(activationConstraint);
        return;
      }
      if (isDistanceConstraint(activationConstraint)) {
        this.handlePending(activationConstraint);
        return;
      }
    }
    this.handleStart();
  }
  detach() {
    this.listeners.removeAll();
    this.windowListeners.removeAll();
    setTimeout(this.documentListeners.removeAll, 50);
    if (this.timeoutId !== null) {
      clearTimeout(this.timeoutId);
      this.timeoutId = null;
    }
  }
  handlePending(constraint, offset) {
    const {
      active,
      onPending
    } = this.props;
    onPending(active, constraint, this.initialCoordinates, offset);
  }
  handleStart() {
    const {
      initialCoordinates
    } = this;
    const {
      onStart
    } = this.props;
    if (initialCoordinates) {
      this.activated = true;
      this.documentListeners.add(EventName.Click, stopPropagation, {
        capture: true
      });
      this.removeTextSelection();
      this.documentListeners.add(EventName.SelectionChange, this.removeTextSelection);
      onStart(initialCoordinates);
    }
  }
  handleMove(event) {
    var _getEventCoordinates2;
    const {
      activated,
      initialCoordinates,
      props
    } = this;
    const {
      onMove,
      options: {
        activationConstraint
      }
    } = props;
    if (!initialCoordinates) {
      return;
    }
    const coordinates = (_getEventCoordinates2 = getEventCoordinates(event)) != null ? _getEventCoordinates2 : defaultCoordinates;
    const delta = subtract(initialCoordinates, coordinates);
    if (!activated && activationConstraint) {
      if (isDistanceConstraint(activationConstraint)) {
        if (activationConstraint.tolerance != null && hasExceededDistance(delta, activationConstraint.tolerance)) {
          return this.handleCancel();
        }
        if (hasExceededDistance(delta, activationConstraint.distance)) {
          return this.handleStart();
        }
      }
      if (isDelayConstraint(activationConstraint)) {
        if (hasExceededDistance(delta, activationConstraint.tolerance)) {
          return this.handleCancel();
        }
      }
      this.handlePending(activationConstraint, delta);
      return;
    }
    if (event.cancelable) {
      event.preventDefault();
    }
    onMove(coordinates);
  }
  handleEnd() {
    const {
      onAbort,
      onEnd
    } = this.props;
    this.detach();
    if (!this.activated) {
      onAbort(this.props.active);
    }
    onEnd();
  }
  handleCancel() {
    const {
      onAbort,
      onCancel
    } = this.props;
    this.detach();
    if (!this.activated) {
      onAbort(this.props.active);
    }
    onCancel();
  }
  handleKeydown(event) {
    if (event.code === KeyboardCode.Esc) {
      this.handleCancel();
    }
  }
  removeTextSelection() {
    var _this$document$getSel;
    (_this$document$getSel = this.document.getSelection()) == null ? void 0 : _this$document$getSel.removeAllRanges();
  }
}
const events = {
  cancel: {
    name: "pointercancel"
  },
  move: {
    name: "pointermove"
  },
  end: {
    name: "pointerup"
  }
};
class PointerSensor extends AbstractPointerSensor {
  constructor(props) {
    const {
      event
    } = props;
    const listenerTarget = getOwnerDocument(event.target);
    super(props, events, listenerTarget);
  }
}
PointerSensor.activators = [{
  eventName: "onPointerDown",
  handler: (_ref, _ref2) => {
    let {
      nativeEvent: event
    } = _ref;
    let {
      onActivation
    } = _ref2;
    if (!event.isPrimary || event.button !== 0) {
      return false;
    }
    onActivation == null ? void 0 : onActivation({
      event
    });
    return true;
  }
}];
const events$1 = {
  move: {
    name: "mousemove"
  },
  end: {
    name: "mouseup"
  }
};
var MouseButton;
(function(MouseButton2) {
  MouseButton2[MouseButton2["RightClick"] = 2] = "RightClick";
})(MouseButton || (MouseButton = {}));
class MouseSensor extends AbstractPointerSensor {
  constructor(props) {
    super(props, events$1, getOwnerDocument(props.event.target));
  }
}
MouseSensor.activators = [{
  eventName: "onMouseDown",
  handler: (_ref, _ref2) => {
    let {
      nativeEvent: event
    } = _ref;
    let {
      onActivation
    } = _ref2;
    if (event.button === MouseButton.RightClick) {
      return false;
    }
    onActivation == null ? void 0 : onActivation({
      event
    });
    return true;
  }
}];
const events$2 = {
  cancel: {
    name: "touchcancel"
  },
  move: {
    name: "touchmove"
  },
  end: {
    name: "touchend"
  }
};
class TouchSensor extends AbstractPointerSensor {
  constructor(props) {
    super(props, events$2);
  }
  static setup() {
    window.addEventListener(events$2.move.name, noop2, {
      capture: false,
      passive: false
    });
    return function teardown() {
      window.removeEventListener(events$2.move.name, noop2);
    };
    function noop2() {
    }
  }
}
TouchSensor.activators = [{
  eventName: "onTouchStart",
  handler: (_ref, _ref2) => {
    let {
      nativeEvent: event
    } = _ref;
    let {
      onActivation
    } = _ref2;
    const {
      touches
    } = event;
    if (touches.length > 1) {
      return false;
    }
    onActivation == null ? void 0 : onActivation({
      event
    });
    return true;
  }
}];
var AutoScrollActivator;
(function(AutoScrollActivator2) {
  AutoScrollActivator2[AutoScrollActivator2["Pointer"] = 0] = "Pointer";
  AutoScrollActivator2[AutoScrollActivator2["DraggableRect"] = 1] = "DraggableRect";
})(AutoScrollActivator || (AutoScrollActivator = {}));
var TraversalOrder;
(function(TraversalOrder2) {
  TraversalOrder2[TraversalOrder2["TreeOrder"] = 0] = "TreeOrder";
  TraversalOrder2[TraversalOrder2["ReversedTreeOrder"] = 1] = "ReversedTreeOrder";
})(TraversalOrder || (TraversalOrder = {}));
function useAutoScroller(_ref) {
  let {
    acceleration,
    activator = AutoScrollActivator.Pointer,
    canScroll,
    draggingRect,
    enabled,
    interval = 5,
    order = TraversalOrder.TreeOrder,
    pointerCoordinates,
    scrollableAncestors,
    scrollableAncestorRects,
    delta,
    threshold
  } = _ref;
  const scrollIntent = useScrollIntent({
    delta,
    disabled: !enabled
  });
  const [setAutoScrollInterval, clearAutoScrollInterval] = useInterval();
  const scrollSpeed = useRef({
    x: 0,
    y: 0
  });
  const scrollDirection = useRef({
    x: 0,
    y: 0
  });
  const rect = useMemo(() => {
    switch (activator) {
      case AutoScrollActivator.Pointer:
        return pointerCoordinates ? {
          top: pointerCoordinates.y,
          bottom: pointerCoordinates.y,
          left: pointerCoordinates.x,
          right: pointerCoordinates.x
        } : null;
      case AutoScrollActivator.DraggableRect:
        return draggingRect;
    }
  }, [activator, draggingRect, pointerCoordinates]);
  const scrollContainerRef = useRef(null);
  const autoScroll = useCallback(() => {
    const scrollContainer = scrollContainerRef.current;
    if (!scrollContainer) {
      return;
    }
    const scrollLeft = scrollSpeed.current.x * scrollDirection.current.x;
    const scrollTop = scrollSpeed.current.y * scrollDirection.current.y;
    scrollContainer.scrollBy(scrollLeft, scrollTop);
  }, []);
  const sortedScrollableAncestors = useMemo(() => order === TraversalOrder.TreeOrder ? [...scrollableAncestors].reverse() : scrollableAncestors, [order, scrollableAncestors]);
  useEffect(
    () => {
      if (!enabled || !scrollableAncestors.length || !rect) {
        clearAutoScrollInterval();
        return;
      }
      for (const scrollContainer of sortedScrollableAncestors) {
        if ((canScroll == null ? void 0 : canScroll(scrollContainer)) === false) {
          continue;
        }
        const index = scrollableAncestors.indexOf(scrollContainer);
        const scrollContainerRect = scrollableAncestorRects[index];
        if (!scrollContainerRect) {
          continue;
        }
        const {
          direction,
          speed
        } = getScrollDirectionAndSpeed(scrollContainer, scrollContainerRect, rect, acceleration, threshold);
        for (const axis of ["x", "y"]) {
          if (!scrollIntent[axis][direction[axis]]) {
            speed[axis] = 0;
            direction[axis] = 0;
          }
        }
        if (speed.x > 0 || speed.y > 0) {
          clearAutoScrollInterval();
          scrollContainerRef.current = scrollContainer;
          setAutoScrollInterval(autoScroll, interval);
          scrollSpeed.current = speed;
          scrollDirection.current = direction;
          return;
        }
      }
      scrollSpeed.current = {
        x: 0,
        y: 0
      };
      scrollDirection.current = {
        x: 0,
        y: 0
      };
      clearAutoScrollInterval();
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [
      acceleration,
      autoScroll,
      canScroll,
      clearAutoScrollInterval,
      enabled,
      interval,
      // eslint-disable-next-line react-hooks/exhaustive-deps
      JSON.stringify(rect),
      // eslint-disable-next-line react-hooks/exhaustive-deps
      JSON.stringify(scrollIntent),
      setAutoScrollInterval,
      scrollableAncestors,
      sortedScrollableAncestors,
      scrollableAncestorRects,
      // eslint-disable-next-line react-hooks/exhaustive-deps
      JSON.stringify(threshold)
    ]
  );
}
const defaultScrollIntent = {
  x: {
    [Direction.Backward]: false,
    [Direction.Forward]: false
  },
  y: {
    [Direction.Backward]: false,
    [Direction.Forward]: false
  }
};
function useScrollIntent(_ref2) {
  let {
    delta,
    disabled
  } = _ref2;
  const previousDelta = usePrevious(delta);
  return useLazyMemo((previousIntent) => {
    if (disabled || !previousDelta || !previousIntent) {
      return defaultScrollIntent;
    }
    const direction = {
      x: Math.sign(delta.x - previousDelta.x),
      y: Math.sign(delta.y - previousDelta.y)
    };
    return {
      x: {
        [Direction.Backward]: previousIntent.x[Direction.Backward] || direction.x === -1,
        [Direction.Forward]: previousIntent.x[Direction.Forward] || direction.x === 1
      },
      y: {
        [Direction.Backward]: previousIntent.y[Direction.Backward] || direction.y === -1,
        [Direction.Forward]: previousIntent.y[Direction.Forward] || direction.y === 1
      }
    };
  }, [disabled, delta, previousDelta]);
}
function useCachedNode(draggableNodes, id) {
  const draggableNode = id != null ? draggableNodes.get(id) : void 0;
  const node = draggableNode ? draggableNode.node.current : null;
  return useLazyMemo((cachedNode) => {
    var _ref;
    if (id == null) {
      return null;
    }
    return (_ref = node != null ? node : cachedNode) != null ? _ref : null;
  }, [node, id]);
}
function useCombineActivators(sensors, getSyntheticHandler) {
  return useMemo(() => sensors.reduce((accumulator, sensor) => {
    const {
      sensor: Sensor
    } = sensor;
    const sensorActivators = Sensor.activators.map((activator) => ({
      eventName: activator.eventName,
      handler: getSyntheticHandler(activator.handler, sensor)
    }));
    return [...accumulator, ...sensorActivators];
  }, []), [sensors, getSyntheticHandler]);
}
var MeasuringStrategy;
(function(MeasuringStrategy2) {
  MeasuringStrategy2[MeasuringStrategy2["Always"] = 0] = "Always";
  MeasuringStrategy2[MeasuringStrategy2["BeforeDragging"] = 1] = "BeforeDragging";
  MeasuringStrategy2[MeasuringStrategy2["WhileDragging"] = 2] = "WhileDragging";
})(MeasuringStrategy || (MeasuringStrategy = {}));
var MeasuringFrequency;
(function(MeasuringFrequency2) {
  MeasuringFrequency2["Optimized"] = "optimized";
})(MeasuringFrequency || (MeasuringFrequency = {}));
const defaultValue = /* @__PURE__ */ new Map();
function useDroppableMeasuring(containers, _ref) {
  let {
    dragging,
    dependencies,
    config
  } = _ref;
  const [queue, setQueue] = useState(null);
  const {
    frequency,
    measure,
    strategy
  } = config;
  const containersRef = useRef(containers);
  const disabled = isDisabled();
  const disabledRef = useLatestValue(disabled);
  const measureDroppableContainers = useCallback(function(ids2) {
    if (ids2 === void 0) {
      ids2 = [];
    }
    if (disabledRef.current) {
      return;
    }
    setQueue((value) => {
      if (value === null) {
        return ids2;
      }
      return value.concat(ids2.filter((id) => !value.includes(id)));
    });
  }, [disabledRef]);
  const timeoutId = useRef(null);
  const droppableRects = useLazyMemo((previousValue) => {
    if (disabled && !dragging) {
      return defaultValue;
    }
    if (!previousValue || previousValue === defaultValue || containersRef.current !== containers || queue != null) {
      const map = /* @__PURE__ */ new Map();
      for (let container of containers) {
        if (!container) {
          continue;
        }
        if (queue && queue.length > 0 && !queue.includes(container.id) && container.rect.current) {
          map.set(container.id, container.rect.current);
          continue;
        }
        const node = container.node.current;
        const rect = node ? new Rect(measure(node), node) : null;
        container.rect.current = rect;
        if (rect) {
          map.set(container.id, rect);
        }
      }
      return map;
    }
    return previousValue;
  }, [containers, queue, dragging, disabled, measure]);
  useEffect(() => {
    containersRef.current = containers;
  }, [containers]);
  useEffect(
    () => {
      if (disabled) {
        return;
      }
      measureDroppableContainers();
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [dragging, disabled]
  );
  useEffect(
    () => {
      if (queue && queue.length > 0) {
        setQueue(null);
      }
    },
    //eslint-disable-next-line react-hooks/exhaustive-deps
    [JSON.stringify(queue)]
  );
  useEffect(
    () => {
      if (disabled || typeof frequency !== "number" || timeoutId.current !== null) {
        return;
      }
      timeoutId.current = setTimeout(() => {
        measureDroppableContainers();
        timeoutId.current = null;
      }, frequency);
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [frequency, disabled, measureDroppableContainers, ...dependencies]
  );
  return {
    droppableRects,
    measureDroppableContainers,
    measuringScheduled: queue != null
  };
  function isDisabled() {
    switch (strategy) {
      case MeasuringStrategy.Always:
        return false;
      case MeasuringStrategy.BeforeDragging:
        return dragging;
      default:
        return !dragging;
    }
  }
}
function useInitialValue(value, computeFn) {
  return useLazyMemo((previousValue) => {
    if (!value) {
      return null;
    }
    if (previousValue) {
      return previousValue;
    }
    return typeof computeFn === "function" ? computeFn(value) : value;
  }, [computeFn, value]);
}
function useInitialRect(node, measure) {
  return useInitialValue(node, measure);
}
function useMutationObserver(_ref) {
  let {
    callback,
    disabled
  } = _ref;
  const handleMutations = useEvent(callback);
  const mutationObserver = useMemo(() => {
    if (disabled || typeof window === "undefined" || typeof window.MutationObserver === "undefined") {
      return void 0;
    }
    const {
      MutationObserver
    } = window;
    return new MutationObserver(handleMutations);
  }, [handleMutations, disabled]);
  useEffect(() => {
    return () => mutationObserver == null ? void 0 : mutationObserver.disconnect();
  }, [mutationObserver]);
  return mutationObserver;
}
function useResizeObserver(_ref) {
  let {
    callback,
    disabled
  } = _ref;
  const handleResize = useEvent(callback);
  const resizeObserver = useMemo(
    () => {
      if (disabled || typeof window === "undefined" || typeof window.ResizeObserver === "undefined") {
        return void 0;
      }
      const {
        ResizeObserver: ResizeObserver2
      } = window;
      return new ResizeObserver2(handleResize);
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [disabled]
  );
  useEffect(() => {
    return () => resizeObserver == null ? void 0 : resizeObserver.disconnect();
  }, [resizeObserver]);
  return resizeObserver;
}
function defaultMeasure(element) {
  return new Rect(getClientRect(element), element);
}
function useRect(element, measure, fallbackRect) {
  if (measure === void 0) {
    measure = defaultMeasure;
  }
  const [rect, setRect] = useState(null);
  function measureRect() {
    setRect((currentRect) => {
      if (!element) {
        return null;
      }
      if (element.isConnected === false) {
        var _ref;
        return (_ref = currentRect != null ? currentRect : fallbackRect) != null ? _ref : null;
      }
      const newRect = measure(element);
      if (JSON.stringify(currentRect) === JSON.stringify(newRect)) {
        return currentRect;
      }
      return newRect;
    });
  }
  const mutationObserver = useMutationObserver({
    callback(records) {
      if (!element) {
        return;
      }
      for (const record of records) {
        const {
          type,
          target
        } = record;
        if (type === "childList" && target instanceof HTMLElement && target.contains(element)) {
          measureRect();
          break;
        }
      }
    }
  });
  const resizeObserver = useResizeObserver({
    callback: measureRect
  });
  useIsomorphicLayoutEffect$1(() => {
    measureRect();
    if (element) {
      resizeObserver == null ? void 0 : resizeObserver.observe(element);
      mutationObserver == null ? void 0 : mutationObserver.observe(document.body, {
        childList: true,
        subtree: true
      });
    } else {
      resizeObserver == null ? void 0 : resizeObserver.disconnect();
      mutationObserver == null ? void 0 : mutationObserver.disconnect();
    }
  }, [element]);
  return rect;
}
function useRectDelta(rect) {
  const initialRect = useInitialValue(rect);
  return getRectDelta(rect, initialRect);
}
const defaultValue$1 = [];
function useScrollableAncestors(node) {
  const previousNode = useRef(node);
  const ancestors = useLazyMemo((previousValue) => {
    if (!node) {
      return defaultValue$1;
    }
    if (previousValue && previousValue !== defaultValue$1 && node && previousNode.current && node.parentNode === previousNode.current.parentNode) {
      return previousValue;
    }
    return getScrollableAncestors(node);
  }, [node]);
  useEffect(() => {
    previousNode.current = node;
  }, [node]);
  return ancestors;
}
function useScrollOffsets(elements) {
  const [scrollCoordinates, setScrollCoordinates] = useState(null);
  const prevElements = useRef(elements);
  const handleScroll = useCallback((event) => {
    const scrollingElement = getScrollableElement(event.target);
    if (!scrollingElement) {
      return;
    }
    setScrollCoordinates((scrollCoordinates2) => {
      if (!scrollCoordinates2) {
        return null;
      }
      scrollCoordinates2.set(scrollingElement, getScrollCoordinates(scrollingElement));
      return new Map(scrollCoordinates2);
    });
  }, []);
  useEffect(() => {
    const previousElements = prevElements.current;
    if (elements !== previousElements) {
      cleanup(previousElements);
      const entries = elements.map((element) => {
        const scrollableElement = getScrollableElement(element);
        if (scrollableElement) {
          scrollableElement.addEventListener("scroll", handleScroll, {
            passive: true
          });
          return [scrollableElement, getScrollCoordinates(scrollableElement)];
        }
        return null;
      }).filter((entry) => entry != null);
      setScrollCoordinates(entries.length ? new Map(entries) : null);
      prevElements.current = elements;
    }
    return () => {
      cleanup(elements);
      cleanup(previousElements);
    };
    function cleanup(elements2) {
      elements2.forEach((element) => {
        const scrollableElement = getScrollableElement(element);
        scrollableElement == null ? void 0 : scrollableElement.removeEventListener("scroll", handleScroll);
      });
    }
  }, [handleScroll, elements]);
  return useMemo(() => {
    if (elements.length) {
      return scrollCoordinates ? Array.from(scrollCoordinates.values()).reduce((acc, coordinates) => add(acc, coordinates), defaultCoordinates) : getScrollOffsets(elements);
    }
    return defaultCoordinates;
  }, [elements, scrollCoordinates]);
}
function useScrollOffsetsDelta(scrollOffsets, dependencies) {
  if (dependencies === void 0) {
    dependencies = [];
  }
  const initialScrollOffsets = useRef(null);
  useEffect(
    () => {
      initialScrollOffsets.current = null;
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    dependencies
  );
  useEffect(() => {
    const hasScrollOffsets = scrollOffsets !== defaultCoordinates;
    if (hasScrollOffsets && !initialScrollOffsets.current) {
      initialScrollOffsets.current = scrollOffsets;
    }
    if (!hasScrollOffsets && initialScrollOffsets.current) {
      initialScrollOffsets.current = null;
    }
  }, [scrollOffsets]);
  return initialScrollOffsets.current ? subtract(scrollOffsets, initialScrollOffsets.current) : defaultCoordinates;
}
function useSensorSetup(sensors) {
  useEffect(
    () => {
      if (!canUseDOM) {
        return;
      }
      const teardownFns = sensors.map((_ref) => {
        let {
          sensor
        } = _ref;
        return sensor.setup == null ? void 0 : sensor.setup();
      });
      return () => {
        for (const teardown of teardownFns) {
          teardown == null ? void 0 : teardown();
        }
      };
    },
    // TO-DO: Sensors length could theoretically change which would not be a valid dependency
    // eslint-disable-next-line react-hooks/exhaustive-deps
    sensors.map((_ref2) => {
      let {
        sensor
      } = _ref2;
      return sensor;
    })
  );
}
function useSyntheticListeners(listeners, id) {
  return useMemo(() => {
    return listeners.reduce((acc, _ref) => {
      let {
        eventName,
        handler
      } = _ref;
      acc[eventName] = (event) => {
        handler(event, id);
      };
      return acc;
    }, {});
  }, [listeners, id]);
}
function useWindowRect(element) {
  return useMemo(() => element ? getWindowClientRect(element) : null, [element]);
}
const defaultValue$2 = [];
function useRects(elements, measure) {
  if (measure === void 0) {
    measure = getClientRect;
  }
  const [firstElement] = elements;
  const windowRect = useWindowRect(firstElement ? getWindow(firstElement) : null);
  const [rects, setRects] = useState(defaultValue$2);
  function measureRects() {
    setRects(() => {
      if (!elements.length) {
        return defaultValue$2;
      }
      return elements.map((element) => isDocumentScrollingElement(element) ? windowRect : new Rect(measure(element), element));
    });
  }
  const resizeObserver = useResizeObserver({
    callback: measureRects
  });
  useIsomorphicLayoutEffect$1(() => {
    resizeObserver == null ? void 0 : resizeObserver.disconnect();
    measureRects();
    elements.forEach((element) => resizeObserver == null ? void 0 : resizeObserver.observe(element));
  }, [elements]);
  return rects;
}
function getMeasurableNode(node) {
  if (!node) {
    return null;
  }
  if (node.children.length > 1) {
    return node;
  }
  const firstChild = node.children[0];
  return isHTMLElement(firstChild) ? firstChild : node;
}
function useDragOverlayMeasuring(_ref) {
  let {
    measure
  } = _ref;
  const [rect, setRect] = useState(null);
  const handleResize = useCallback((entries) => {
    for (const {
      target
    } of entries) {
      if (isHTMLElement(target)) {
        setRect((rect2) => {
          const newRect = measure(target);
          return rect2 ? {
            ...rect2,
            width: newRect.width,
            height: newRect.height
          } : newRect;
        });
        break;
      }
    }
  }, [measure]);
  const resizeObserver = useResizeObserver({
    callback: handleResize
  });
  const handleNodeChange = useCallback((element) => {
    const node = getMeasurableNode(element);
    resizeObserver == null ? void 0 : resizeObserver.disconnect();
    if (node) {
      resizeObserver == null ? void 0 : resizeObserver.observe(node);
    }
    setRect(node ? measure(node) : null);
  }, [measure, resizeObserver]);
  const [nodeRef, setRef] = useNodeRef(handleNodeChange);
  return useMemo(() => ({
    nodeRef,
    rect,
    setRef
  }), [rect, nodeRef, setRef]);
}
const defaultSensors = [{
  sensor: PointerSensor,
  options: {}
}, {
  sensor: KeyboardSensor,
  options: {}
}];
const defaultData = {
  current: {}
};
const defaultMeasuringConfiguration = {
  draggable: {
    measure: getTransformAgnosticClientRect
  },
  droppable: {
    measure: getTransformAgnosticClientRect,
    strategy: MeasuringStrategy.WhileDragging,
    frequency: MeasuringFrequency.Optimized
  },
  dragOverlay: {
    measure: getClientRect
  }
};
class DroppableContainersMap extends Map {
  get(id) {
    var _super$get;
    return id != null ? (_super$get = super.get(id)) != null ? _super$get : void 0 : void 0;
  }
  toArray() {
    return Array.from(this.values());
  }
  getEnabled() {
    return this.toArray().filter((_ref) => {
      let {
        disabled
      } = _ref;
      return !disabled;
    });
  }
  getNodeFor(id) {
    var _this$get$node$curren, _this$get;
    return (_this$get$node$curren = (_this$get = this.get(id)) == null ? void 0 : _this$get.node.current) != null ? _this$get$node$curren : void 0;
  }
}
const defaultPublicContext = {
  activatorEvent: null,
  active: null,
  activeNode: null,
  activeNodeRect: null,
  collisions: null,
  containerNodeRect: null,
  draggableNodes: /* @__PURE__ */ new Map(),
  droppableRects: /* @__PURE__ */ new Map(),
  droppableContainers: /* @__PURE__ */ new DroppableContainersMap(),
  over: null,
  dragOverlay: {
    nodeRef: {
      current: null
    },
    rect: null,
    setRef: noop
  },
  scrollableAncestors: [],
  scrollableAncestorRects: [],
  measuringConfiguration: defaultMeasuringConfiguration,
  measureDroppableContainers: noop,
  windowRect: null,
  measuringScheduled: false
};
const defaultInternalContext = {
  activatorEvent: null,
  activators: [],
  active: null,
  activeNodeRect: null,
  ariaDescribedById: {
    draggable: ""
  },
  dispatch: noop,
  draggableNodes: /* @__PURE__ */ new Map(),
  over: null,
  measureDroppableContainers: noop
};
const InternalContext = /* @__PURE__ */ createContext(defaultInternalContext);
const PublicContext = /* @__PURE__ */ createContext(defaultPublicContext);
function getInitialState() {
  return {
    draggable: {
      active: null,
      initialCoordinates: {
        x: 0,
        y: 0
      },
      nodes: /* @__PURE__ */ new Map(),
      translate: {
        x: 0,
        y: 0
      }
    },
    droppable: {
      containers: new DroppableContainersMap()
    }
  };
}
function reducer(state, action) {
  switch (action.type) {
    case Action.DragStart:
      return {
        ...state,
        draggable: {
          ...state.draggable,
          initialCoordinates: action.initialCoordinates,
          active: action.active
        }
      };
    case Action.DragMove:
      if (state.draggable.active == null) {
        return state;
      }
      return {
        ...state,
        draggable: {
          ...state.draggable,
          translate: {
            x: action.coordinates.x - state.draggable.initialCoordinates.x,
            y: action.coordinates.y - state.draggable.initialCoordinates.y
          }
        }
      };
    case Action.DragEnd:
    case Action.DragCancel:
      return {
        ...state,
        draggable: {
          ...state.draggable,
          active: null,
          initialCoordinates: {
            x: 0,
            y: 0
          },
          translate: {
            x: 0,
            y: 0
          }
        }
      };
    case Action.RegisterDroppable: {
      const {
        element
      } = action;
      const {
        id
      } = element;
      const containers = new DroppableContainersMap(state.droppable.containers);
      containers.set(id, element);
      return {
        ...state,
        droppable: {
          ...state.droppable,
          containers
        }
      };
    }
    case Action.SetDroppableDisabled: {
      const {
        id,
        key,
        disabled
      } = action;
      const element = state.droppable.containers.get(id);
      if (!element || key !== element.key) {
        return state;
      }
      const containers = new DroppableContainersMap(state.droppable.containers);
      containers.set(id, {
        ...element,
        disabled
      });
      return {
        ...state,
        droppable: {
          ...state.droppable,
          containers
        }
      };
    }
    case Action.UnregisterDroppable: {
      const {
        id,
        key
      } = action;
      const element = state.droppable.containers.get(id);
      if (!element || key !== element.key) {
        return state;
      }
      const containers = new DroppableContainersMap(state.droppable.containers);
      containers.delete(id);
      return {
        ...state,
        droppable: {
          ...state.droppable,
          containers
        }
      };
    }
    default: {
      return state;
    }
  }
}
function RestoreFocus(_ref) {
  let {
    disabled
  } = _ref;
  const {
    active,
    activatorEvent,
    draggableNodes
  } = useContext(InternalContext);
  const previousActivatorEvent = usePrevious(activatorEvent);
  const previousActiveId = usePrevious(active == null ? void 0 : active.id);
  useEffect(() => {
    if (disabled) {
      return;
    }
    if (!activatorEvent && previousActivatorEvent && previousActiveId != null) {
      if (!isKeyboardEvent(previousActivatorEvent)) {
        return;
      }
      if (document.activeElement === previousActivatorEvent.target) {
        return;
      }
      const draggableNode = draggableNodes.get(previousActiveId);
      if (!draggableNode) {
        return;
      }
      const {
        activatorNode,
        node
      } = draggableNode;
      if (!activatorNode.current && !node.current) {
        return;
      }
      requestAnimationFrame(() => {
        for (const element of [activatorNode.current, node.current]) {
          if (!element) {
            continue;
          }
          const focusableNode = findFirstFocusableNode(element);
          if (focusableNode) {
            focusableNode.focus();
            break;
          }
        }
      });
    }
  }, [activatorEvent, disabled, draggableNodes, previousActiveId, previousActivatorEvent]);
  return null;
}
function applyModifiers(modifiers, _ref) {
  let {
    transform,
    ...args
  } = _ref;
  return modifiers != null && modifiers.length ? modifiers.reduce((accumulator, modifier) => {
    return modifier({
      transform: accumulator,
      ...args
    });
  }, transform) : transform;
}
function useMeasuringConfiguration(config) {
  return useMemo(
    () => ({
      draggable: {
        ...defaultMeasuringConfiguration.draggable,
        ...config == null ? void 0 : config.draggable
      },
      droppable: {
        ...defaultMeasuringConfiguration.droppable,
        ...config == null ? void 0 : config.droppable
      },
      dragOverlay: {
        ...defaultMeasuringConfiguration.dragOverlay,
        ...config == null ? void 0 : config.dragOverlay
      }
    }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [config == null ? void 0 : config.draggable, config == null ? void 0 : config.droppable, config == null ? void 0 : config.dragOverlay]
  );
}
function useLayoutShiftScrollCompensation(_ref) {
  let {
    activeNode,
    measure,
    initialRect,
    config = true
  } = _ref;
  const initialized = useRef(false);
  const {
    x,
    y
  } = typeof config === "boolean" ? {
    x: config,
    y: config
  } : config;
  useIsomorphicLayoutEffect$1(() => {
    const disabled = !x && !y;
    if (disabled || !activeNode) {
      initialized.current = false;
      return;
    }
    if (initialized.current || !initialRect) {
      return;
    }
    const node = activeNode == null ? void 0 : activeNode.node.current;
    if (!node || node.isConnected === false) {
      return;
    }
    const rect = measure(node);
    const rectDelta = getRectDelta(rect, initialRect);
    if (!x) {
      rectDelta.x = 0;
    }
    if (!y) {
      rectDelta.y = 0;
    }
    initialized.current = true;
    if (Math.abs(rectDelta.x) > 0 || Math.abs(rectDelta.y) > 0) {
      const firstScrollableAncestor = getFirstScrollableAncestor(node);
      if (firstScrollableAncestor) {
        firstScrollableAncestor.scrollBy({
          top: rectDelta.y,
          left: rectDelta.x
        });
      }
    }
  }, [activeNode, x, y, initialRect, measure]);
}
const ActiveDraggableContext = /* @__PURE__ */ createContext({
  ...defaultCoordinates,
  scaleX: 1,
  scaleY: 1
});
var Status;
(function(Status2) {
  Status2[Status2["Uninitialized"] = 0] = "Uninitialized";
  Status2[Status2["Initializing"] = 1] = "Initializing";
  Status2[Status2["Initialized"] = 2] = "Initialized";
})(Status || (Status = {}));
const DndContext = /* @__PURE__ */ memo$2(function DndContext2(_ref) {
  var _sensorContext$curren, _dragOverlay$nodeRef$, _dragOverlay$rect, _over$rect;
  let {
    id,
    accessibility,
    autoScroll = true,
    children,
    sensors = defaultSensors,
    collisionDetection = rectIntersection,
    measuring,
    modifiers,
    ...props
  } = _ref;
  const store = useReducer(reducer, void 0, getInitialState);
  const [state, dispatch] = store;
  const [dispatchMonitorEvent, registerMonitorListener] = useDndMonitorProvider();
  const [status, setStatus] = useState(Status.Uninitialized);
  const isInitialized = status === Status.Initialized;
  const {
    draggable: {
      active: activeId,
      nodes: draggableNodes,
      translate
    },
    droppable: {
      containers: droppableContainers
    }
  } = state;
  const node = activeId != null ? draggableNodes.get(activeId) : null;
  const activeRects = useRef({
    initial: null,
    translated: null
  });
  const active = useMemo(() => {
    var _node$data;
    return activeId != null ? {
      id: activeId,
      // It's possible for the active node to unmount while dragging
      data: (_node$data = node == null ? void 0 : node.data) != null ? _node$data : defaultData,
      rect: activeRects
    } : null;
  }, [activeId, node]);
  const activeRef = useRef(null);
  const [activeSensor, setActiveSensor] = useState(null);
  const [activatorEvent, setActivatorEvent] = useState(null);
  const latestProps = useLatestValue(props, Object.values(props));
  const draggableDescribedById = useUniqueId("DndDescribedBy", id);
  const enabledDroppableContainers = useMemo(() => droppableContainers.getEnabled(), [droppableContainers]);
  const measuringConfiguration = useMeasuringConfiguration(measuring);
  const {
    droppableRects,
    measureDroppableContainers,
    measuringScheduled
  } = useDroppableMeasuring(enabledDroppableContainers, {
    dragging: isInitialized,
    dependencies: [translate.x, translate.y],
    config: measuringConfiguration.droppable
  });
  const activeNode = useCachedNode(draggableNodes, activeId);
  const activationCoordinates = useMemo(() => activatorEvent ? getEventCoordinates(activatorEvent) : null, [activatorEvent]);
  const autoScrollOptions = getAutoScrollerOptions();
  const initialActiveNodeRect = useInitialRect(activeNode, measuringConfiguration.draggable.measure);
  useLayoutShiftScrollCompensation({
    activeNode: activeId != null ? draggableNodes.get(activeId) : null,
    config: autoScrollOptions.layoutShiftCompensation,
    initialRect: initialActiveNodeRect,
    measure: measuringConfiguration.draggable.measure
  });
  const activeNodeRect = useRect(activeNode, measuringConfiguration.draggable.measure, initialActiveNodeRect);
  const containerNodeRect = useRect(activeNode ? activeNode.parentElement : null);
  const sensorContext = useRef({
    activatorEvent: null,
    active: null,
    activeNode,
    collisionRect: null,
    collisions: null,
    droppableRects,
    draggableNodes,
    draggingNode: null,
    draggingNodeRect: null,
    droppableContainers,
    over: null,
    scrollableAncestors: [],
    scrollAdjustedTranslate: null
  });
  const overNode = droppableContainers.getNodeFor((_sensorContext$curren = sensorContext.current.over) == null ? void 0 : _sensorContext$curren.id);
  const dragOverlay = useDragOverlayMeasuring({
    measure: measuringConfiguration.dragOverlay.measure
  });
  const draggingNode = (_dragOverlay$nodeRef$ = dragOverlay.nodeRef.current) != null ? _dragOverlay$nodeRef$ : activeNode;
  const draggingNodeRect = isInitialized ? (_dragOverlay$rect = dragOverlay.rect) != null ? _dragOverlay$rect : activeNodeRect : null;
  const usesDragOverlay = Boolean(dragOverlay.nodeRef.current && dragOverlay.rect);
  const nodeRectDelta = useRectDelta(usesDragOverlay ? null : activeNodeRect);
  const windowRect = useWindowRect(draggingNode ? getWindow(draggingNode) : null);
  const scrollableAncestors = useScrollableAncestors(isInitialized ? overNode != null ? overNode : activeNode : null);
  const scrollableAncestorRects = useRects(scrollableAncestors);
  const modifiedTranslate = applyModifiers(modifiers, {
    transform: {
      x: translate.x - nodeRectDelta.x,
      y: translate.y - nodeRectDelta.y,
      scaleX: 1,
      scaleY: 1
    },
    activatorEvent,
    active,
    activeNodeRect,
    containerNodeRect,
    draggingNodeRect,
    over: sensorContext.current.over,
    overlayNodeRect: dragOverlay.rect,
    scrollableAncestors,
    scrollableAncestorRects,
    windowRect
  });
  const pointerCoordinates = activationCoordinates ? add(activationCoordinates, translate) : null;
  const scrollOffsets = useScrollOffsets(scrollableAncestors);
  const scrollAdjustment = useScrollOffsetsDelta(scrollOffsets);
  const activeNodeScrollDelta = useScrollOffsetsDelta(scrollOffsets, [activeNodeRect]);
  const scrollAdjustedTranslate = add(modifiedTranslate, scrollAdjustment);
  const collisionRect = draggingNodeRect ? getAdjustedRect(draggingNodeRect, modifiedTranslate) : null;
  const collisions = active && collisionRect ? collisionDetection({
    active,
    collisionRect,
    droppableRects,
    droppableContainers: enabledDroppableContainers,
    pointerCoordinates
  }) : null;
  const overId = getFirstCollision(collisions, "id");
  const [over, setOver] = useState(null);
  const appliedTranslate = usesDragOverlay ? modifiedTranslate : add(modifiedTranslate, activeNodeScrollDelta);
  const transform = adjustScale(appliedTranslate, (_over$rect = over == null ? void 0 : over.rect) != null ? _over$rect : null, activeNodeRect);
  const activeSensorRef = useRef(null);
  const instantiateSensor = useCallback(
    (event, _ref2) => {
      let {
        sensor: Sensor,
        options
      } = _ref2;
      if (activeRef.current == null) {
        return;
      }
      const activeNode2 = draggableNodes.get(activeRef.current);
      if (!activeNode2) {
        return;
      }
      const activatorEvent2 = event.nativeEvent;
      const sensorInstance = new Sensor({
        active: activeRef.current,
        activeNode: activeNode2,
        event: activatorEvent2,
        options,
        // Sensors need to be instantiated with refs for arguments that change over time
        // otherwise they are frozen in time with the stale arguments
        context: sensorContext,
        onAbort(id2) {
          const draggableNode = draggableNodes.get(id2);
          if (!draggableNode) {
            return;
          }
          const {
            onDragAbort
          } = latestProps.current;
          const event2 = {
            id: id2
          };
          onDragAbort == null ? void 0 : onDragAbort(event2);
          dispatchMonitorEvent({
            type: "onDragAbort",
            event: event2
          });
        },
        onPending(id2, constraint, initialCoordinates, offset) {
          const draggableNode = draggableNodes.get(id2);
          if (!draggableNode) {
            return;
          }
          const {
            onDragPending
          } = latestProps.current;
          const event2 = {
            id: id2,
            constraint,
            initialCoordinates,
            offset
          };
          onDragPending == null ? void 0 : onDragPending(event2);
          dispatchMonitorEvent({
            type: "onDragPending",
            event: event2
          });
        },
        onStart(initialCoordinates) {
          const id2 = activeRef.current;
          if (id2 == null) {
            return;
          }
          const draggableNode = draggableNodes.get(id2);
          if (!draggableNode) {
            return;
          }
          const {
            onDragStart
          } = latestProps.current;
          const event2 = {
            activatorEvent: activatorEvent2,
            active: {
              id: id2,
              data: draggableNode.data,
              rect: activeRects
            }
          };
          unstable_batchedUpdates(() => {
            onDragStart == null ? void 0 : onDragStart(event2);
            setStatus(Status.Initializing);
            dispatch({
              type: Action.DragStart,
              initialCoordinates,
              active: id2
            });
            dispatchMonitorEvent({
              type: "onDragStart",
              event: event2
            });
            setActiveSensor(activeSensorRef.current);
            setActivatorEvent(activatorEvent2);
          });
        },
        onMove(coordinates) {
          dispatch({
            type: Action.DragMove,
            coordinates
          });
        },
        onEnd: createHandler(Action.DragEnd),
        onCancel: createHandler(Action.DragCancel)
      });
      activeSensorRef.current = sensorInstance;
      function createHandler(type) {
        return async function handler() {
          const {
            active: active2,
            collisions: collisions2,
            over: over2,
            scrollAdjustedTranslate: scrollAdjustedTranslate2
          } = sensorContext.current;
          let event2 = null;
          if (active2 && scrollAdjustedTranslate2) {
            const {
              cancelDrop
            } = latestProps.current;
            event2 = {
              activatorEvent: activatorEvent2,
              active: active2,
              collisions: collisions2,
              delta: scrollAdjustedTranslate2,
              over: over2
            };
            if (type === Action.DragEnd && typeof cancelDrop === "function") {
              const shouldCancel = await Promise.resolve(cancelDrop(event2));
              if (shouldCancel) {
                type = Action.DragCancel;
              }
            }
          }
          activeRef.current = null;
          unstable_batchedUpdates(() => {
            dispatch({
              type
            });
            setStatus(Status.Uninitialized);
            setOver(null);
            setActiveSensor(null);
            setActivatorEvent(null);
            activeSensorRef.current = null;
            const eventName = type === Action.DragEnd ? "onDragEnd" : "onDragCancel";
            if (event2) {
              const handler2 = latestProps.current[eventName];
              handler2 == null ? void 0 : handler2(event2);
              dispatchMonitorEvent({
                type: eventName,
                event: event2
              });
            }
          });
        };
      }
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [draggableNodes]
  );
  const bindActivatorToSensorInstantiator = useCallback((handler, sensor) => {
    return (event, active2) => {
      const nativeEvent = event.nativeEvent;
      const activeDraggableNode = draggableNodes.get(active2);
      if (
        // Another sensor is already instantiating
        activeRef.current !== null || // No active draggable
        !activeDraggableNode || // Event has already been captured
        nativeEvent.dndKit || nativeEvent.defaultPrevented
      ) {
        return;
      }
      const activationContext = {
        active: activeDraggableNode
      };
      const shouldActivate = handler(event, sensor.options, activationContext);
      if (shouldActivate === true) {
        nativeEvent.dndKit = {
          capturedBy: sensor.sensor
        };
        activeRef.current = active2;
        instantiateSensor(event, sensor);
      }
    };
  }, [draggableNodes, instantiateSensor]);
  const activators = useCombineActivators(sensors, bindActivatorToSensorInstantiator);
  useSensorSetup(sensors);
  useIsomorphicLayoutEffect$1(() => {
    if (activeNodeRect && status === Status.Initializing) {
      setStatus(Status.Initialized);
    }
  }, [activeNodeRect, status]);
  useEffect(
    () => {
      const {
        onDragMove
      } = latestProps.current;
      const {
        active: active2,
        activatorEvent: activatorEvent2,
        collisions: collisions2,
        over: over2
      } = sensorContext.current;
      if (!active2 || !activatorEvent2) {
        return;
      }
      const event = {
        active: active2,
        activatorEvent: activatorEvent2,
        collisions: collisions2,
        delta: {
          x: scrollAdjustedTranslate.x,
          y: scrollAdjustedTranslate.y
        },
        over: over2
      };
      unstable_batchedUpdates(() => {
        onDragMove == null ? void 0 : onDragMove(event);
        dispatchMonitorEvent({
          type: "onDragMove",
          event
        });
      });
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [scrollAdjustedTranslate.x, scrollAdjustedTranslate.y]
  );
  useEffect(
    () => {
      const {
        active: active2,
        activatorEvent: activatorEvent2,
        collisions: collisions2,
        droppableContainers: droppableContainers2,
        scrollAdjustedTranslate: scrollAdjustedTranslate2
      } = sensorContext.current;
      if (!active2 || activeRef.current == null || !activatorEvent2 || !scrollAdjustedTranslate2) {
        return;
      }
      const {
        onDragOver
      } = latestProps.current;
      const overContainer = droppableContainers2.get(overId);
      const over2 = overContainer && overContainer.rect.current ? {
        id: overContainer.id,
        rect: overContainer.rect.current,
        data: overContainer.data,
        disabled: overContainer.disabled
      } : null;
      const event = {
        active: active2,
        activatorEvent: activatorEvent2,
        collisions: collisions2,
        delta: {
          x: scrollAdjustedTranslate2.x,
          y: scrollAdjustedTranslate2.y
        },
        over: over2
      };
      unstable_batchedUpdates(() => {
        setOver(over2);
        onDragOver == null ? void 0 : onDragOver(event);
        dispatchMonitorEvent({
          type: "onDragOver",
          event
        });
      });
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [overId]
  );
  useIsomorphicLayoutEffect$1(() => {
    sensorContext.current = {
      activatorEvent,
      active,
      activeNode,
      collisionRect,
      collisions,
      droppableRects,
      draggableNodes,
      draggingNode,
      draggingNodeRect,
      droppableContainers,
      over,
      scrollableAncestors,
      scrollAdjustedTranslate
    };
    activeRects.current = {
      initial: draggingNodeRect,
      translated: collisionRect
    };
  }, [active, activeNode, collisions, collisionRect, draggableNodes, draggingNode, draggingNodeRect, droppableRects, droppableContainers, over, scrollableAncestors, scrollAdjustedTranslate]);
  useAutoScroller({
    ...autoScrollOptions,
    delta: translate,
    draggingRect: collisionRect,
    pointerCoordinates,
    scrollableAncestors,
    scrollableAncestorRects
  });
  const publicContext = useMemo(() => {
    const context = {
      active,
      activeNode,
      activeNodeRect,
      activatorEvent,
      collisions,
      containerNodeRect,
      dragOverlay,
      draggableNodes,
      droppableContainers,
      droppableRects,
      over,
      measureDroppableContainers,
      scrollableAncestors,
      scrollableAncestorRects,
      measuringConfiguration,
      measuringScheduled,
      windowRect
    };
    return context;
  }, [active, activeNode, activeNodeRect, activatorEvent, collisions, containerNodeRect, dragOverlay, draggableNodes, droppableContainers, droppableRects, over, measureDroppableContainers, scrollableAncestors, scrollableAncestorRects, measuringConfiguration, measuringScheduled, windowRect]);
  const internalContext = useMemo(() => {
    const context = {
      activatorEvent,
      activators,
      active,
      activeNodeRect,
      ariaDescribedById: {
        draggable: draggableDescribedById
      },
      dispatch,
      draggableNodes,
      over,
      measureDroppableContainers
    };
    return context;
  }, [activatorEvent, activators, active, activeNodeRect, dispatch, draggableDescribedById, draggableNodes, over, measureDroppableContainers]);
  return React__default.createElement(DndMonitorContext.Provider, {
    value: registerMonitorListener
  }, React__default.createElement(InternalContext.Provider, {
    value: internalContext
  }, React__default.createElement(PublicContext.Provider, {
    value: publicContext
  }, React__default.createElement(ActiveDraggableContext.Provider, {
    value: transform
  }, children)), React__default.createElement(RestoreFocus, {
    disabled: (accessibility == null ? void 0 : accessibility.restoreFocus) === false
  })), React__default.createElement(Accessibility, {
    ...accessibility,
    hiddenTextDescribedById: draggableDescribedById
  }));
  function getAutoScrollerOptions() {
    const activeSensorDisablesAutoscroll = (activeSensor == null ? void 0 : activeSensor.autoScrollEnabled) === false;
    const autoScrollGloballyDisabled = typeof autoScroll === "object" ? autoScroll.enabled === false : autoScroll === false;
    const enabled = isInitialized && !activeSensorDisablesAutoscroll && !autoScrollGloballyDisabled;
    if (typeof autoScroll === "object") {
      return {
        ...autoScroll,
        enabled
      };
    }
    return {
      enabled
    };
  }
});
const NullContext = /* @__PURE__ */ createContext(null);
const defaultRole = "button";
const ID_PREFIX$1 = "Draggable";
function useDraggable(_ref) {
  let {
    id,
    data,
    disabled = false,
    attributes
  } = _ref;
  const key = useUniqueId(ID_PREFIX$1);
  const {
    activators,
    activatorEvent,
    active,
    activeNodeRect,
    ariaDescribedById,
    draggableNodes,
    over
  } = useContext(InternalContext);
  const {
    role = defaultRole,
    roleDescription = "draggable",
    tabIndex = 0
  } = attributes != null ? attributes : {};
  const isDragging = (active == null ? void 0 : active.id) === id;
  const transform = useContext(isDragging ? ActiveDraggableContext : NullContext);
  const [node, setNodeRef] = useNodeRef();
  const [activatorNode, setActivatorNodeRef] = useNodeRef();
  const listeners = useSyntheticListeners(activators, id);
  const dataRef = useLatestValue(data);
  useIsomorphicLayoutEffect$1(
    () => {
      draggableNodes.set(id, {
        id,
        key,
        node,
        activatorNode,
        data: dataRef
      });
      return () => {
        const node2 = draggableNodes.get(id);
        if (node2 && node2.key === key) {
          draggableNodes.delete(id);
        }
      };
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [draggableNodes, id]
  );
  const memoizedAttributes = useMemo(() => ({
    role,
    tabIndex,
    "aria-disabled": disabled,
    "aria-pressed": isDragging && role === defaultRole ? true : void 0,
    "aria-roledescription": roleDescription,
    "aria-describedby": ariaDescribedById.draggable
  }), [disabled, role, tabIndex, isDragging, roleDescription, ariaDescribedById.draggable]);
  return {
    active,
    activatorEvent,
    activeNodeRect,
    attributes: memoizedAttributes,
    isDragging,
    listeners: disabled ? void 0 : listeners,
    node,
    over,
    setNodeRef,
    setActivatorNodeRef,
    transform
  };
}
function useDndContext() {
  return useContext(PublicContext);
}
const ID_PREFIX$1$1 = "Droppable";
const defaultResizeObserverConfig = {
  timeout: 25
};
function useDroppable(_ref) {
  let {
    data,
    disabled = false,
    id,
    resizeObserverConfig
  } = _ref;
  const key = useUniqueId(ID_PREFIX$1$1);
  const {
    active,
    dispatch,
    over,
    measureDroppableContainers
  } = useContext(InternalContext);
  const previous = useRef({
    disabled
  });
  const resizeObserverConnected = useRef(false);
  const rect = useRef(null);
  const callbackId = useRef(null);
  const {
    disabled: resizeObserverDisabled,
    updateMeasurementsFor,
    timeout: resizeObserverTimeout
  } = {
    ...defaultResizeObserverConfig,
    ...resizeObserverConfig
  };
  const ids2 = useLatestValue(updateMeasurementsFor != null ? updateMeasurementsFor : id);
  const handleResize = useCallback(
    () => {
      if (!resizeObserverConnected.current) {
        resizeObserverConnected.current = true;
        return;
      }
      if (callbackId.current != null) {
        clearTimeout(callbackId.current);
      }
      callbackId.current = setTimeout(() => {
        measureDroppableContainers(Array.isArray(ids2.current) ? ids2.current : [ids2.current]);
        callbackId.current = null;
      }, resizeObserverTimeout);
    },
    //eslint-disable-next-line react-hooks/exhaustive-deps
    [resizeObserverTimeout]
  );
  const resizeObserver = useResizeObserver({
    callback: handleResize,
    disabled: resizeObserverDisabled || !active
  });
  const handleNodeChange = useCallback((newElement, previousElement) => {
    if (!resizeObserver) {
      return;
    }
    if (previousElement) {
      resizeObserver.unobserve(previousElement);
      resizeObserverConnected.current = false;
    }
    if (newElement) {
      resizeObserver.observe(newElement);
    }
  }, [resizeObserver]);
  const [nodeRef, setNodeRef] = useNodeRef(handleNodeChange);
  const dataRef = useLatestValue(data);
  useEffect(() => {
    if (!resizeObserver || !nodeRef.current) {
      return;
    }
    resizeObserver.disconnect();
    resizeObserverConnected.current = false;
    resizeObserver.observe(nodeRef.current);
  }, [nodeRef, resizeObserver]);
  useEffect(
    () => {
      dispatch({
        type: Action.RegisterDroppable,
        element: {
          id,
          key,
          disabled,
          node: nodeRef,
          rect,
          data: dataRef
        }
      });
      return () => dispatch({
        type: Action.UnregisterDroppable,
        key,
        id
      });
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [id]
  );
  useEffect(() => {
    if (disabled !== previous.current.disabled) {
      dispatch({
        type: Action.SetDroppableDisabled,
        id,
        key,
        disabled
      });
      previous.current.disabled = disabled;
    }
  }, [id, key, disabled, dispatch]);
  return {
    active,
    rect,
    isOver: (over == null ? void 0 : over.id) === id,
    node: nodeRef,
    over,
    setNodeRef
  };
}
function arrayMove(array, from, to) {
  const newArray = array.slice();
  newArray.splice(to < 0 ? newArray.length + to : to, 0, newArray.splice(from, 1)[0]);
  return newArray;
}
function getSortedRects(items, rects) {
  return items.reduce((accumulator, id, index) => {
    const rect = rects.get(id);
    if (rect) {
      accumulator[index] = rect;
    }
    return accumulator;
  }, Array(items.length));
}
function isValidIndex(index) {
  return index !== null && index >= 0;
}
function itemsEqual(a, b) {
  if (a === b) {
    return true;
  }
  if (a.length !== b.length) {
    return false;
  }
  for (let i = 0; i < a.length; i++) {
    if (a[i] !== b[i]) {
      return false;
    }
  }
  return true;
}
function normalizeDisabled(disabled) {
  if (typeof disabled === "boolean") {
    return {
      draggable: disabled,
      droppable: disabled
    };
  }
  return disabled;
}
const defaultScale = {
  scaleX: 1,
  scaleY: 1
};
const horizontalListSortingStrategy = (_ref) => {
  var _rects$activeIndex;
  let {
    rects,
    activeNodeRect: fallbackActiveRect,
    activeIndex,
    overIndex,
    index
  } = _ref;
  const activeNodeRect = (_rects$activeIndex = rects[activeIndex]) != null ? _rects$activeIndex : fallbackActiveRect;
  if (!activeNodeRect) {
    return null;
  }
  const itemGap = getItemGap(rects, index, activeIndex);
  if (index === activeIndex) {
    const newIndexRect = rects[overIndex];
    if (!newIndexRect) {
      return null;
    }
    return {
      x: activeIndex < overIndex ? newIndexRect.left + newIndexRect.width - (activeNodeRect.left + activeNodeRect.width) : newIndexRect.left - activeNodeRect.left,
      y: 0,
      ...defaultScale
    };
  }
  if (index > activeIndex && index <= overIndex) {
    return {
      x: -activeNodeRect.width - itemGap,
      y: 0,
      ...defaultScale
    };
  }
  if (index < activeIndex && index >= overIndex) {
    return {
      x: activeNodeRect.width + itemGap,
      y: 0,
      ...defaultScale
    };
  }
  return {
    x: 0,
    y: 0,
    ...defaultScale
  };
};
function getItemGap(rects, index, activeIndex) {
  const currentRect = rects[index];
  const previousRect = rects[index - 1];
  const nextRect = rects[index + 1];
  if (!currentRect || !previousRect && !nextRect) {
    return 0;
  }
  if (activeIndex < index) {
    return previousRect ? currentRect.left - (previousRect.left + previousRect.width) : nextRect.left - (currentRect.left + currentRect.width);
  }
  return nextRect ? nextRect.left - (currentRect.left + currentRect.width) : currentRect.left - (previousRect.left + previousRect.width);
}
const rectSortingStrategy = (_ref) => {
  let {
    rects,
    activeIndex,
    overIndex,
    index
  } = _ref;
  const newRects = arrayMove(rects, overIndex, activeIndex);
  const oldRect = rects[index];
  const newRect = newRects[index];
  if (!newRect || !oldRect) {
    return null;
  }
  return {
    x: newRect.left - oldRect.left,
    y: newRect.top - oldRect.top,
    scaleX: newRect.width / oldRect.width,
    scaleY: newRect.height / oldRect.height
  };
};
const ID_PREFIX = "Sortable";
const Context = /* @__PURE__ */ React__default.createContext({
  activeIndex: -1,
  containerId: ID_PREFIX,
  disableTransforms: false,
  items: [],
  overIndex: -1,
  useDragOverlay: false,
  sortedRects: [],
  strategy: rectSortingStrategy,
  disabled: {
    draggable: false,
    droppable: false
  }
});
function SortableContext(_ref) {
  let {
    children,
    id,
    items: userDefinedItems,
    strategy = rectSortingStrategy,
    disabled: disabledProp = false
  } = _ref;
  const {
    active,
    dragOverlay,
    droppableRects,
    over,
    measureDroppableContainers
  } = useDndContext();
  const containerId = useUniqueId(ID_PREFIX, id);
  const useDragOverlay = Boolean(dragOverlay.rect !== null);
  const items = useMemo(() => userDefinedItems.map((item) => typeof item === "object" && "id" in item ? item.id : item), [userDefinedItems]);
  const isDragging = active != null;
  const activeIndex = active ? items.indexOf(active.id) : -1;
  const overIndex = over ? items.indexOf(over.id) : -1;
  const previousItemsRef = useRef(items);
  const itemsHaveChanged = !itemsEqual(items, previousItemsRef.current);
  const disableTransforms = overIndex !== -1 && activeIndex === -1 || itemsHaveChanged;
  const disabled = normalizeDisabled(disabledProp);
  useIsomorphicLayoutEffect$1(() => {
    if (itemsHaveChanged && isDragging) {
      measureDroppableContainers(items);
    }
  }, [itemsHaveChanged, items, isDragging, measureDroppableContainers]);
  useEffect(() => {
    previousItemsRef.current = items;
  }, [items]);
  const contextValue = useMemo(
    () => ({
      activeIndex,
      containerId,
      disabled,
      disableTransforms,
      items,
      overIndex,
      useDragOverlay,
      sortedRects: getSortedRects(items, droppableRects),
      strategy
    }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [activeIndex, containerId, disabled.draggable, disabled.droppable, disableTransforms, items, overIndex, droppableRects, useDragOverlay, strategy]
  );
  return React__default.createElement(Context.Provider, {
    value: contextValue
  }, children);
}
const defaultNewIndexGetter = (_ref) => {
  let {
    id,
    items,
    activeIndex,
    overIndex
  } = _ref;
  return arrayMove(items, activeIndex, overIndex).indexOf(id);
};
const defaultAnimateLayoutChanges = (_ref2) => {
  let {
    containerId,
    isSorting,
    wasDragging,
    index,
    items,
    newIndex,
    previousItems,
    previousContainerId,
    transition
  } = _ref2;
  if (!transition || !wasDragging) {
    return false;
  }
  if (previousItems !== items && index === newIndex) {
    return false;
  }
  if (isSorting) {
    return true;
  }
  return newIndex !== index && containerId === previousContainerId;
};
const defaultTransition = {
  duration: 200,
  easing: "ease"
};
const transitionProperty = "transform";
const disabledTransition = /* @__PURE__ */ CSS$1.Transition.toString({
  property: transitionProperty,
  duration: 0,
  easing: "linear"
});
const defaultAttributes$1 = {
  roleDescription: "sortable"
};
function useDerivedTransform(_ref) {
  let {
    disabled,
    index,
    node,
    rect
  } = _ref;
  const [derivedTransform, setDerivedtransform] = useState(null);
  const previousIndex = useRef(index);
  useIsomorphicLayoutEffect$1(() => {
    if (!disabled && index !== previousIndex.current && node.current) {
      const initial = rect.current;
      if (initial) {
        const current = getClientRect(node.current, {
          ignoreTransform: true
        });
        const delta = {
          x: initial.left - current.left,
          y: initial.top - current.top,
          scaleX: initial.width / current.width,
          scaleY: initial.height / current.height
        };
        if (delta.x || delta.y) {
          setDerivedtransform(delta);
        }
      }
    }
    if (index !== previousIndex.current) {
      previousIndex.current = index;
    }
  }, [disabled, index, node, rect]);
  useEffect(() => {
    if (derivedTransform) {
      setDerivedtransform(null);
    }
  }, [derivedTransform]);
  return derivedTransform;
}
function useSortable(_ref) {
  let {
    animateLayoutChanges = defaultAnimateLayoutChanges,
    attributes: userDefinedAttributes,
    disabled: localDisabled,
    data: customData,
    getNewIndex = defaultNewIndexGetter,
    id,
    strategy: localStrategy,
    resizeObserverConfig,
    transition = defaultTransition
  } = _ref;
  const {
    items,
    containerId,
    activeIndex,
    disabled: globalDisabled,
    disableTransforms,
    sortedRects,
    overIndex,
    useDragOverlay,
    strategy: globalStrategy
  } = useContext(Context);
  const disabled = normalizeLocalDisabled(localDisabled, globalDisabled);
  const index = items.indexOf(id);
  const data = useMemo(() => ({
    sortable: {
      containerId,
      index,
      items
    },
    ...customData
  }), [containerId, customData, index, items]);
  const itemsAfterCurrentSortable = useMemo(() => items.slice(items.indexOf(id)), [items, id]);
  const {
    rect,
    node,
    isOver,
    setNodeRef: setDroppableNodeRef
  } = useDroppable({
    id,
    data,
    disabled: disabled.droppable,
    resizeObserverConfig: {
      updateMeasurementsFor: itemsAfterCurrentSortable,
      ...resizeObserverConfig
    }
  });
  const {
    active,
    activatorEvent,
    activeNodeRect,
    attributes,
    setNodeRef: setDraggableNodeRef,
    listeners,
    isDragging,
    over,
    setActivatorNodeRef,
    transform
  } = useDraggable({
    id,
    data,
    attributes: {
      ...defaultAttributes$1,
      ...userDefinedAttributes
    },
    disabled: disabled.draggable
  });
  const setNodeRef = useCombinedRefs(setDroppableNodeRef, setDraggableNodeRef);
  const isSorting = Boolean(active);
  const displaceItem = isSorting && !disableTransforms && isValidIndex(activeIndex) && isValidIndex(overIndex);
  const shouldDisplaceDragSource = !useDragOverlay && isDragging;
  const dragSourceDisplacement = shouldDisplaceDragSource && displaceItem ? transform : null;
  const strategy = localStrategy != null ? localStrategy : globalStrategy;
  const finalTransform = displaceItem ? dragSourceDisplacement != null ? dragSourceDisplacement : strategy({
    rects: sortedRects,
    activeNodeRect,
    activeIndex,
    overIndex,
    index
  }) : null;
  const newIndex = isValidIndex(activeIndex) && isValidIndex(overIndex) ? getNewIndex({
    id,
    items,
    activeIndex,
    overIndex
  }) : index;
  const activeId = active == null ? void 0 : active.id;
  const previous = useRef({
    activeId,
    items,
    newIndex,
    containerId
  });
  const itemsHaveChanged = items !== previous.current.items;
  const shouldAnimateLayoutChanges = animateLayoutChanges({
    active,
    containerId,
    isDragging,
    isSorting,
    id,
    index,
    items,
    newIndex: previous.current.newIndex,
    previousItems: previous.current.items,
    previousContainerId: previous.current.containerId,
    transition,
    wasDragging: previous.current.activeId != null
  });
  const derivedTransform = useDerivedTransform({
    disabled: !shouldAnimateLayoutChanges,
    index,
    node,
    rect
  });
  useEffect(() => {
    if (isSorting && previous.current.newIndex !== newIndex) {
      previous.current.newIndex = newIndex;
    }
    if (containerId !== previous.current.containerId) {
      previous.current.containerId = containerId;
    }
    if (items !== previous.current.items) {
      previous.current.items = items;
    }
  }, [isSorting, newIndex, containerId, items]);
  useEffect(() => {
    if (activeId === previous.current.activeId) {
      return;
    }
    if (activeId != null && previous.current.activeId == null) {
      previous.current.activeId = activeId;
      return;
    }
    const timeoutId = setTimeout(() => {
      previous.current.activeId = activeId;
    }, 50);
    return () => clearTimeout(timeoutId);
  }, [activeId]);
  return {
    active,
    activeIndex,
    attributes,
    data,
    rect,
    index,
    newIndex,
    items,
    isOver,
    isSorting,
    isDragging,
    listeners,
    node,
    overIndex,
    over,
    setNodeRef,
    setActivatorNodeRef,
    setDroppableNodeRef,
    setDraggableNodeRef,
    transform: derivedTransform != null ? derivedTransform : finalTransform,
    transition: getTransition()
  };
  function getTransition() {
    if (
      // Temporarily disable transitions for a single frame to set up derived transforms
      derivedTransform || // Or to prevent items jumping to back to their "new" position when items change
      itemsHaveChanged && previous.current.newIndex === index
    ) {
      return disabledTransition;
    }
    if (shouldDisplaceDragSource && !isKeyboardEvent(activatorEvent) || !transition) {
      return void 0;
    }
    if (isSorting || shouldAnimateLayoutChanges) {
      return CSS$1.Transition.toString({
        ...transition,
        property: transitionProperty
      });
    }
    return void 0;
  }
}
function normalizeLocalDisabled(localDisabled, globalDisabled) {
  var _localDisabled$dragga, _localDisabled$droppa;
  if (typeof localDisabled === "boolean") {
    return {
      draggable: localDisabled,
      // Backwards compatibility
      droppable: false
    };
  }
  return {
    draggable: (_localDisabled$dragga = localDisabled == null ? void 0 : localDisabled.draggable) != null ? _localDisabled$dragga : globalDisabled.draggable,
    droppable: (_localDisabled$droppa = localDisabled == null ? void 0 : localDisabled.droppable) != null ? _localDisabled$droppa : globalDisabled.droppable
  };
}
[KeyboardCode.Down, KeyboardCode.Right, KeyboardCode.Up, KeyboardCode.Left];
/**
   * table-core
   *
   * Copyright (c) TanStack
   *
   * This source code is licensed under the MIT license found in the
   * LICENSE.md file in the root directory of this source tree.
   *
   * @license MIT
   */
function functionalUpdate(updater, input) {
  return typeof updater === "function" ? updater(input) : updater;
}
function makeStateUpdater(key, instance) {
  return (updater) => {
    instance.setState((old) => {
      return {
        ...old,
        [key]: functionalUpdate(updater, old[key])
      };
    });
  };
}
function isFunction(d) {
  return d instanceof Function;
}
function isNumberArray(d) {
  return Array.isArray(d) && d.every((val) => typeof val === "number");
}
function flattenBy(arr, getChildren) {
  const flat = [];
  const recurse = (subArr) => {
    subArr.forEach((item) => {
      flat.push(item);
      const children = getChildren(item);
      if (children != null && children.length) {
        recurse(children);
      }
    });
  };
  recurse(arr);
  return flat;
}
function memo$1(getDeps, fn, opts) {
  let deps = [];
  let result;
  return (depArgs) => {
    let depTime;
    if (opts.key && opts.debug) depTime = Date.now();
    const newDeps = getDeps(depArgs);
    const depsChanged = newDeps.length !== deps.length || newDeps.some((dep, index) => deps[index] !== dep);
    if (!depsChanged) {
      return result;
    }
    deps = newDeps;
    let resultTime;
    if (opts.key && opts.debug) resultTime = Date.now();
    result = fn(...newDeps);
    opts == null || opts.onChange == null || opts.onChange(result);
    if (opts.key && opts.debug) {
      if (opts != null && opts.debug()) {
        const depEndTime = Math.round((Date.now() - depTime) * 100) / 100;
        const resultEndTime = Math.round((Date.now() - resultTime) * 100) / 100;
        const resultFpsPercentage = resultEndTime / 16;
        const pad = (str, num) => {
          str = String(str);
          while (str.length < num) {
            str = " " + str;
          }
          return str;
        };
        console.info(`%c⏱ ${pad(resultEndTime, 5)} /${pad(depEndTime, 5)} ms`, `
            font-size: .6rem;
            font-weight: bold;
            color: hsl(${Math.max(0, Math.min(120 - 120 * resultFpsPercentage, 120))}deg 100% 31%);`, opts == null ? void 0 : opts.key);
      }
    }
    return result;
  };
}
function getMemoOptions(tableOptions, debugLevel, key, onChange) {
  return {
    debug: () => {
      var _tableOptions$debugAl;
      return (_tableOptions$debugAl = tableOptions == null ? void 0 : tableOptions.debugAll) != null ? _tableOptions$debugAl : tableOptions[debugLevel];
    },
    key: false,
    onChange
  };
}
function createCell(table, row, column, columnId) {
  const getRenderValue = () => {
    var _cell$getValue;
    return (_cell$getValue = cell.getValue()) != null ? _cell$getValue : table.options.renderFallbackValue;
  };
  const cell = {
    id: `${row.id}_${column.id}`,
    row,
    column,
    getValue: () => row.getValue(columnId),
    renderValue: getRenderValue,
    getContext: memo$1(() => [table, column, row, cell], (table2, column2, row2, cell2) => ({
      table: table2,
      column: column2,
      row: row2,
      cell: cell2,
      getValue: cell2.getValue,
      renderValue: cell2.renderValue
    }), getMemoOptions(table.options, "debugCells"))
  };
  table._features.forEach((feature) => {
    feature.createCell == null || feature.createCell(cell, column, row, table);
  }, {});
  return cell;
}
function createColumn(table, columnDef, depth, parent) {
  var _ref, _resolvedColumnDef$id;
  const defaultColumn = table._getDefaultColumnDef();
  const resolvedColumnDef = {
    ...defaultColumn,
    ...columnDef
  };
  const accessorKey = resolvedColumnDef.accessorKey;
  let id = (_ref = (_resolvedColumnDef$id = resolvedColumnDef.id) != null ? _resolvedColumnDef$id : accessorKey ? typeof String.prototype.replaceAll === "function" ? accessorKey.replaceAll(".", "_") : accessorKey.replace(/\./g, "_") : void 0) != null ? _ref : typeof resolvedColumnDef.header === "string" ? resolvedColumnDef.header : void 0;
  let accessorFn;
  if (resolvedColumnDef.accessorFn) {
    accessorFn = resolvedColumnDef.accessorFn;
  } else if (accessorKey) {
    if (accessorKey.includes(".")) {
      accessorFn = (originalRow) => {
        let result = originalRow;
        for (const key of accessorKey.split(".")) {
          var _result;
          result = (_result = result) == null ? void 0 : _result[key];
        }
        return result;
      };
    } else {
      accessorFn = (originalRow) => originalRow[resolvedColumnDef.accessorKey];
    }
  }
  if (!id) {
    throw new Error();
  }
  let column = {
    id: `${String(id)}`,
    accessorFn,
    parent,
    depth,
    columnDef: resolvedColumnDef,
    columns: [],
    getFlatColumns: memo$1(() => [true], () => {
      var _column$columns;
      return [column, ...(_column$columns = column.columns) == null ? void 0 : _column$columns.flatMap((d) => d.getFlatColumns())];
    }, getMemoOptions(table.options, "debugColumns")),
    getLeafColumns: memo$1(() => [table._getOrderColumnsFn()], (orderColumns2) => {
      var _column$columns2;
      if ((_column$columns2 = column.columns) != null && _column$columns2.length) {
        let leafColumns = column.columns.flatMap((column2) => column2.getLeafColumns());
        return orderColumns2(leafColumns);
      }
      return [column];
    }, getMemoOptions(table.options, "debugColumns"))
  };
  for (const feature of table._features) {
    feature.createColumn == null || feature.createColumn(column, table);
  }
  return column;
}
const debug = "debugHeaders";
function createHeader(table, column, options) {
  var _options$id;
  const id = (_options$id = options.id) != null ? _options$id : column.id;
  let header = {
    id,
    column,
    index: options.index,
    isPlaceholder: !!options.isPlaceholder,
    placeholderId: options.placeholderId,
    depth: options.depth,
    subHeaders: [],
    colSpan: 0,
    rowSpan: 0,
    headerGroup: null,
    getLeafHeaders: () => {
      const leafHeaders = [];
      const recurseHeader = (h) => {
        if (h.subHeaders && h.subHeaders.length) {
          h.subHeaders.map(recurseHeader);
        }
        leafHeaders.push(h);
      };
      recurseHeader(header);
      return leafHeaders;
    },
    getContext: () => ({
      table,
      header,
      column
    })
  };
  table._features.forEach((feature) => {
    feature.createHeader == null || feature.createHeader(header, table);
  });
  return header;
}
const Headers$1 = {
  createTable: (table) => {
    table.getHeaderGroups = memo$1(() => [table.getAllColumns(), table.getVisibleLeafColumns(), table.getState().columnPinning.left, table.getState().columnPinning.right], (allColumns, leafColumns, left, right) => {
      var _left$map$filter, _right$map$filter;
      const leftColumns = (_left$map$filter = left == null ? void 0 : left.map((columnId) => leafColumns.find((d) => d.id === columnId)).filter(Boolean)) != null ? _left$map$filter : [];
      const rightColumns = (_right$map$filter = right == null ? void 0 : right.map((columnId) => leafColumns.find((d) => d.id === columnId)).filter(Boolean)) != null ? _right$map$filter : [];
      const centerColumns = leafColumns.filter((column) => !(left != null && left.includes(column.id)) && !(right != null && right.includes(column.id)));
      const headerGroups = buildHeaderGroups(allColumns, [...leftColumns, ...centerColumns, ...rightColumns], table);
      return headerGroups;
    }, getMemoOptions(table.options, debug));
    table.getCenterHeaderGroups = memo$1(() => [table.getAllColumns(), table.getVisibleLeafColumns(), table.getState().columnPinning.left, table.getState().columnPinning.right], (allColumns, leafColumns, left, right) => {
      leafColumns = leafColumns.filter((column) => !(left != null && left.includes(column.id)) && !(right != null && right.includes(column.id)));
      return buildHeaderGroups(allColumns, leafColumns, table, "center");
    }, getMemoOptions(table.options, debug));
    table.getLeftHeaderGroups = memo$1(() => [table.getAllColumns(), table.getVisibleLeafColumns(), table.getState().columnPinning.left], (allColumns, leafColumns, left) => {
      var _left$map$filter2;
      const orderedLeafColumns = (_left$map$filter2 = left == null ? void 0 : left.map((columnId) => leafColumns.find((d) => d.id === columnId)).filter(Boolean)) != null ? _left$map$filter2 : [];
      return buildHeaderGroups(allColumns, orderedLeafColumns, table, "left");
    }, getMemoOptions(table.options, debug));
    table.getRightHeaderGroups = memo$1(() => [table.getAllColumns(), table.getVisibleLeafColumns(), table.getState().columnPinning.right], (allColumns, leafColumns, right) => {
      var _right$map$filter2;
      const orderedLeafColumns = (_right$map$filter2 = right == null ? void 0 : right.map((columnId) => leafColumns.find((d) => d.id === columnId)).filter(Boolean)) != null ? _right$map$filter2 : [];
      return buildHeaderGroups(allColumns, orderedLeafColumns, table, "right");
    }, getMemoOptions(table.options, debug));
    table.getFooterGroups = memo$1(() => [table.getHeaderGroups()], (headerGroups) => {
      return [...headerGroups].reverse();
    }, getMemoOptions(table.options, debug));
    table.getLeftFooterGroups = memo$1(() => [table.getLeftHeaderGroups()], (headerGroups) => {
      return [...headerGroups].reverse();
    }, getMemoOptions(table.options, debug));
    table.getCenterFooterGroups = memo$1(() => [table.getCenterHeaderGroups()], (headerGroups) => {
      return [...headerGroups].reverse();
    }, getMemoOptions(table.options, debug));
    table.getRightFooterGroups = memo$1(() => [table.getRightHeaderGroups()], (headerGroups) => {
      return [...headerGroups].reverse();
    }, getMemoOptions(table.options, debug));
    table.getFlatHeaders = memo$1(() => [table.getHeaderGroups()], (headerGroups) => {
      return headerGroups.map((headerGroup) => {
        return headerGroup.headers;
      }).flat();
    }, getMemoOptions(table.options, debug));
    table.getLeftFlatHeaders = memo$1(() => [table.getLeftHeaderGroups()], (left) => {
      return left.map((headerGroup) => {
        return headerGroup.headers;
      }).flat();
    }, getMemoOptions(table.options, debug));
    table.getCenterFlatHeaders = memo$1(() => [table.getCenterHeaderGroups()], (left) => {
      return left.map((headerGroup) => {
        return headerGroup.headers;
      }).flat();
    }, getMemoOptions(table.options, debug));
    table.getRightFlatHeaders = memo$1(() => [table.getRightHeaderGroups()], (left) => {
      return left.map((headerGroup) => {
        return headerGroup.headers;
      }).flat();
    }, getMemoOptions(table.options, debug));
    table.getCenterLeafHeaders = memo$1(() => [table.getCenterFlatHeaders()], (flatHeaders) => {
      return flatHeaders.filter((header) => {
        var _header$subHeaders;
        return !((_header$subHeaders = header.subHeaders) != null && _header$subHeaders.length);
      });
    }, getMemoOptions(table.options, debug));
    table.getLeftLeafHeaders = memo$1(() => [table.getLeftFlatHeaders()], (flatHeaders) => {
      return flatHeaders.filter((header) => {
        var _header$subHeaders2;
        return !((_header$subHeaders2 = header.subHeaders) != null && _header$subHeaders2.length);
      });
    }, getMemoOptions(table.options, debug));
    table.getRightLeafHeaders = memo$1(() => [table.getRightFlatHeaders()], (flatHeaders) => {
      return flatHeaders.filter((header) => {
        var _header$subHeaders3;
        return !((_header$subHeaders3 = header.subHeaders) != null && _header$subHeaders3.length);
      });
    }, getMemoOptions(table.options, debug));
    table.getLeafHeaders = memo$1(() => [table.getLeftHeaderGroups(), table.getCenterHeaderGroups(), table.getRightHeaderGroups()], (left, center, right) => {
      var _left$0$headers, _left$, _center$0$headers, _center$, _right$0$headers, _right$;
      return [...(_left$0$headers = (_left$ = left[0]) == null ? void 0 : _left$.headers) != null ? _left$0$headers : [], ...(_center$0$headers = (_center$ = center[0]) == null ? void 0 : _center$.headers) != null ? _center$0$headers : [], ...(_right$0$headers = (_right$ = right[0]) == null ? void 0 : _right$.headers) != null ? _right$0$headers : []].map((header) => {
        return header.getLeafHeaders();
      }).flat();
    }, getMemoOptions(table.options, debug));
  }
};
function buildHeaderGroups(allColumns, columnsToGroup, table, headerFamily) {
  var _headerGroups$0$heade, _headerGroups$;
  let maxDepth = 0;
  const findMaxDepth = function(columns, depth) {
    if (depth === void 0) {
      depth = 1;
    }
    maxDepth = Math.max(maxDepth, depth);
    columns.filter((column) => column.getIsVisible()).forEach((column) => {
      var _column$columns;
      if ((_column$columns = column.columns) != null && _column$columns.length) {
        findMaxDepth(column.columns, depth + 1);
      }
    }, 0);
  };
  findMaxDepth(allColumns);
  let headerGroups = [];
  const createHeaderGroup = (headersToGroup, depth) => {
    const headerGroup = {
      depth,
      id: [headerFamily, `${depth}`].filter(Boolean).join("_"),
      headers: []
    };
    const pendingParentHeaders = [];
    headersToGroup.forEach((headerToGroup) => {
      const latestPendingParentHeader = [...pendingParentHeaders].reverse()[0];
      const isLeafHeader = headerToGroup.column.depth === headerGroup.depth;
      let column;
      let isPlaceholder = false;
      if (isLeafHeader && headerToGroup.column.parent) {
        column = headerToGroup.column.parent;
      } else {
        column = headerToGroup.column;
        isPlaceholder = true;
      }
      if (latestPendingParentHeader && (latestPendingParentHeader == null ? void 0 : latestPendingParentHeader.column) === column) {
        latestPendingParentHeader.subHeaders.push(headerToGroup);
      } else {
        const header = createHeader(table, column, {
          id: [headerFamily, depth, column.id, headerToGroup == null ? void 0 : headerToGroup.id].filter(Boolean).join("_"),
          isPlaceholder,
          placeholderId: isPlaceholder ? `${pendingParentHeaders.filter((d) => d.column === column).length}` : void 0,
          depth,
          index: pendingParentHeaders.length
        });
        header.subHeaders.push(headerToGroup);
        pendingParentHeaders.push(header);
      }
      headerGroup.headers.push(headerToGroup);
      headerToGroup.headerGroup = headerGroup;
    });
    headerGroups.push(headerGroup);
    if (depth > 0) {
      createHeaderGroup(pendingParentHeaders, depth - 1);
    }
  };
  const bottomHeaders = columnsToGroup.map((column, index) => createHeader(table, column, {
    depth: maxDepth,
    index
  }));
  createHeaderGroup(bottomHeaders, maxDepth - 1);
  headerGroups.reverse();
  const recurseHeadersForSpans = (headers) => {
    const filteredHeaders = headers.filter((header) => header.column.getIsVisible());
    return filteredHeaders.map((header) => {
      let colSpan = 0;
      let rowSpan = 0;
      let childRowSpans = [0];
      if (header.subHeaders && header.subHeaders.length) {
        childRowSpans = [];
        recurseHeadersForSpans(header.subHeaders).forEach((_ref) => {
          let {
            colSpan: childColSpan,
            rowSpan: childRowSpan
          } = _ref;
          colSpan += childColSpan;
          childRowSpans.push(childRowSpan);
        });
      } else {
        colSpan = 1;
      }
      const minChildRowSpan = Math.min(...childRowSpans);
      rowSpan = rowSpan + minChildRowSpan;
      header.colSpan = colSpan;
      header.rowSpan = rowSpan;
      return {
        colSpan,
        rowSpan
      };
    });
  };
  recurseHeadersForSpans((_headerGroups$0$heade = (_headerGroups$ = headerGroups[0]) == null ? void 0 : _headerGroups$.headers) != null ? _headerGroups$0$heade : []);
  return headerGroups;
}
const createRow = (table, id, original, rowIndex, depth, subRows, parentId) => {
  let row = {
    id,
    index: rowIndex,
    original,
    depth,
    parentId,
    _valuesCache: {},
    _uniqueValuesCache: {},
    getValue: (columnId) => {
      if (row._valuesCache.hasOwnProperty(columnId)) {
        return row._valuesCache[columnId];
      }
      const column = table.getColumn(columnId);
      if (!(column != null && column.accessorFn)) {
        return void 0;
      }
      row._valuesCache[columnId] = column.accessorFn(row.original, rowIndex);
      return row._valuesCache[columnId];
    },
    getUniqueValues: (columnId) => {
      if (row._uniqueValuesCache.hasOwnProperty(columnId)) {
        return row._uniqueValuesCache[columnId];
      }
      const column = table.getColumn(columnId);
      if (!(column != null && column.accessorFn)) {
        return void 0;
      }
      if (!column.columnDef.getUniqueValues) {
        row._uniqueValuesCache[columnId] = [row.getValue(columnId)];
        return row._uniqueValuesCache[columnId];
      }
      row._uniqueValuesCache[columnId] = column.columnDef.getUniqueValues(row.original, rowIndex);
      return row._uniqueValuesCache[columnId];
    },
    renderValue: (columnId) => {
      var _row$getValue;
      return (_row$getValue = row.getValue(columnId)) != null ? _row$getValue : table.options.renderFallbackValue;
    },
    subRows: [],
    getLeafRows: () => flattenBy(row.subRows, (d) => d.subRows),
    getParentRow: () => row.parentId ? table.getRow(row.parentId, true) : void 0,
    getParentRows: () => {
      let parentRows = [];
      let currentRow = row;
      while (true) {
        const parentRow = currentRow.getParentRow();
        if (!parentRow) break;
        parentRows.push(parentRow);
        currentRow = parentRow;
      }
      return parentRows.reverse();
    },
    getAllCells: memo$1(() => [table.getAllLeafColumns()], (leafColumns) => {
      return leafColumns.map((column) => {
        return createCell(table, row, column, column.id);
      });
    }, getMemoOptions(table.options, "debugRows")),
    _getAllCellsByColumnId: memo$1(() => [row.getAllCells()], (allCells) => {
      return allCells.reduce((acc, cell) => {
        acc[cell.column.id] = cell;
        return acc;
      }, {});
    }, getMemoOptions(table.options, "debugRows"))
  };
  for (let i = 0; i < table._features.length; i++) {
    const feature = table._features[i];
    feature == null || feature.createRow == null || feature.createRow(row, table);
  }
  return row;
};
const ColumnFaceting = {
  createColumn: (column, table) => {
    column._getFacetedRowModel = table.options.getFacetedRowModel && table.options.getFacetedRowModel(table, column.id);
    column.getFacetedRowModel = () => {
      if (!column._getFacetedRowModel) {
        return table.getPreFilteredRowModel();
      }
      return column._getFacetedRowModel();
    };
    column._getFacetedUniqueValues = table.options.getFacetedUniqueValues && table.options.getFacetedUniqueValues(table, column.id);
    column.getFacetedUniqueValues = () => {
      if (!column._getFacetedUniqueValues) {
        return /* @__PURE__ */ new Map();
      }
      return column._getFacetedUniqueValues();
    };
    column._getFacetedMinMaxValues = table.options.getFacetedMinMaxValues && table.options.getFacetedMinMaxValues(table, column.id);
    column.getFacetedMinMaxValues = () => {
      if (!column._getFacetedMinMaxValues) {
        return void 0;
      }
      return column._getFacetedMinMaxValues();
    };
  }
};
const includesString = (row, columnId, filterValue) => {
  var _filterValue$toString, _row$getValue;
  const search = filterValue == null || (_filterValue$toString = filterValue.toString()) == null ? void 0 : _filterValue$toString.toLowerCase();
  return Boolean((_row$getValue = row.getValue(columnId)) == null || (_row$getValue = _row$getValue.toString()) == null || (_row$getValue = _row$getValue.toLowerCase()) == null ? void 0 : _row$getValue.includes(search));
};
includesString.autoRemove = (val) => testFalsey(val);
const includesStringSensitive = (row, columnId, filterValue) => {
  var _row$getValue2;
  return Boolean((_row$getValue2 = row.getValue(columnId)) == null || (_row$getValue2 = _row$getValue2.toString()) == null ? void 0 : _row$getValue2.includes(filterValue));
};
includesStringSensitive.autoRemove = (val) => testFalsey(val);
const equalsString = (row, columnId, filterValue) => {
  var _row$getValue3;
  return ((_row$getValue3 = row.getValue(columnId)) == null || (_row$getValue3 = _row$getValue3.toString()) == null ? void 0 : _row$getValue3.toLowerCase()) === (filterValue == null ? void 0 : filterValue.toLowerCase());
};
equalsString.autoRemove = (val) => testFalsey(val);
const arrIncludes = (row, columnId, filterValue) => {
  var _row$getValue4;
  return (_row$getValue4 = row.getValue(columnId)) == null ? void 0 : _row$getValue4.includes(filterValue);
};
arrIncludes.autoRemove = (val) => testFalsey(val);
const arrIncludesAll = (row, columnId, filterValue) => {
  return !filterValue.some((val) => {
    var _row$getValue5;
    return !((_row$getValue5 = row.getValue(columnId)) != null && _row$getValue5.includes(val));
  });
};
arrIncludesAll.autoRemove = (val) => testFalsey(val) || !(val != null && val.length);
const arrIncludesSome = (row, columnId, filterValue) => {
  return filterValue.some((val) => {
    var _row$getValue6;
    return (_row$getValue6 = row.getValue(columnId)) == null ? void 0 : _row$getValue6.includes(val);
  });
};
arrIncludesSome.autoRemove = (val) => testFalsey(val) || !(val != null && val.length);
const equals = (row, columnId, filterValue) => {
  return row.getValue(columnId) === filterValue;
};
equals.autoRemove = (val) => testFalsey(val);
const weakEquals = (row, columnId, filterValue) => {
  return row.getValue(columnId) == filterValue;
};
weakEquals.autoRemove = (val) => testFalsey(val);
const inNumberRange = (row, columnId, filterValue) => {
  let [min2, max2] = filterValue;
  const rowValue = row.getValue(columnId);
  return rowValue >= min2 && rowValue <= max2;
};
inNumberRange.resolveFilterValue = (val) => {
  let [unsafeMin, unsafeMax] = val;
  let parsedMin = typeof unsafeMin !== "number" ? parseFloat(unsafeMin) : unsafeMin;
  let parsedMax = typeof unsafeMax !== "number" ? parseFloat(unsafeMax) : unsafeMax;
  let min2 = unsafeMin === null || Number.isNaN(parsedMin) ? -Infinity : parsedMin;
  let max2 = unsafeMax === null || Number.isNaN(parsedMax) ? Infinity : parsedMax;
  if (min2 > max2) {
    const temp = min2;
    min2 = max2;
    max2 = temp;
  }
  return [min2, max2];
};
inNumberRange.autoRemove = (val) => testFalsey(val) || testFalsey(val[0]) && testFalsey(val[1]);
const filterFns = {
  includesString,
  includesStringSensitive,
  equalsString,
  arrIncludes,
  arrIncludesAll,
  arrIncludesSome,
  equals,
  weakEquals,
  inNumberRange
};
function testFalsey(val) {
  return val === void 0 || val === null || val === "";
}
const ColumnFiltering = {
  getDefaultColumnDef: () => {
    return {
      filterFn: "auto"
    };
  },
  getInitialState: (state) => {
    return {
      columnFilters: [],
      ...state
    };
  },
  getDefaultOptions: (table) => {
    return {
      onColumnFiltersChange: makeStateUpdater("columnFilters", table),
      filterFromLeafRows: false,
      maxLeafRowFilterDepth: 100
    };
  },
  createColumn: (column, table) => {
    column.getAutoFilterFn = () => {
      const firstRow = table.getCoreRowModel().flatRows[0];
      const value = firstRow == null ? void 0 : firstRow.getValue(column.id);
      if (typeof value === "string") {
        return filterFns.includesString;
      }
      if (typeof value === "number") {
        return filterFns.inNumberRange;
      }
      if (typeof value === "boolean") {
        return filterFns.equals;
      }
      if (value !== null && typeof value === "object") {
        return filterFns.equals;
      }
      if (Array.isArray(value)) {
        return filterFns.arrIncludes;
      }
      return filterFns.weakEquals;
    };
    column.getFilterFn = () => {
      var _table$options$filter, _table$options$filter2;
      return isFunction(column.columnDef.filterFn) ? column.columnDef.filterFn : column.columnDef.filterFn === "auto" ? column.getAutoFilterFn() : (
        // @ts-ignore
        (_table$options$filter = (_table$options$filter2 = table.options.filterFns) == null ? void 0 : _table$options$filter2[column.columnDef.filterFn]) != null ? _table$options$filter : filterFns[column.columnDef.filterFn]
      );
    };
    column.getCanFilter = () => {
      var _column$columnDef$ena, _table$options$enable, _table$options$enable2;
      return ((_column$columnDef$ena = column.columnDef.enableColumnFilter) != null ? _column$columnDef$ena : true) && ((_table$options$enable = table.options.enableColumnFilters) != null ? _table$options$enable : true) && ((_table$options$enable2 = table.options.enableFilters) != null ? _table$options$enable2 : true) && !!column.accessorFn;
    };
    column.getIsFiltered = () => column.getFilterIndex() > -1;
    column.getFilterValue = () => {
      var _table$getState$colum;
      return (_table$getState$colum = table.getState().columnFilters) == null || (_table$getState$colum = _table$getState$colum.find((d) => d.id === column.id)) == null ? void 0 : _table$getState$colum.value;
    };
    column.getFilterIndex = () => {
      var _table$getState$colum2, _table$getState$colum3;
      return (_table$getState$colum2 = (_table$getState$colum3 = table.getState().columnFilters) == null ? void 0 : _table$getState$colum3.findIndex((d) => d.id === column.id)) != null ? _table$getState$colum2 : -1;
    };
    column.setFilterValue = (value) => {
      table.setColumnFilters((old) => {
        const filterFn = column.getFilterFn();
        const previousFilter = old == null ? void 0 : old.find((d) => d.id === column.id);
        const newFilter = functionalUpdate(value, previousFilter ? previousFilter.value : void 0);
        if (shouldAutoRemoveFilter(filterFn, newFilter, column)) {
          var _old$filter;
          return (_old$filter = old == null ? void 0 : old.filter((d) => d.id !== column.id)) != null ? _old$filter : [];
        }
        const newFilterObj = {
          id: column.id,
          value: newFilter
        };
        if (previousFilter) {
          var _old$map;
          return (_old$map = old == null ? void 0 : old.map((d) => {
            if (d.id === column.id) {
              return newFilterObj;
            }
            return d;
          })) != null ? _old$map : [];
        }
        if (old != null && old.length) {
          return [...old, newFilterObj];
        }
        return [newFilterObj];
      });
    };
  },
  createRow: (row, _table) => {
    row.columnFilters = {};
    row.columnFiltersMeta = {};
  },
  createTable: (table) => {
    table.setColumnFilters = (updater) => {
      const leafColumns = table.getAllLeafColumns();
      const updateFn = (old) => {
        var _functionalUpdate;
        return (_functionalUpdate = functionalUpdate(updater, old)) == null ? void 0 : _functionalUpdate.filter((filter) => {
          const column = leafColumns.find((d) => d.id === filter.id);
          if (column) {
            const filterFn = column.getFilterFn();
            if (shouldAutoRemoveFilter(filterFn, filter.value, column)) {
              return false;
            }
          }
          return true;
        });
      };
      table.options.onColumnFiltersChange == null || table.options.onColumnFiltersChange(updateFn);
    };
    table.resetColumnFilters = (defaultState) => {
      var _table$initialState$c, _table$initialState;
      table.setColumnFilters(defaultState ? [] : (_table$initialState$c = (_table$initialState = table.initialState) == null ? void 0 : _table$initialState.columnFilters) != null ? _table$initialState$c : []);
    };
    table.getPreFilteredRowModel = () => table.getCoreRowModel();
    table.getFilteredRowModel = () => {
      if (!table._getFilteredRowModel && table.options.getFilteredRowModel) {
        table._getFilteredRowModel = table.options.getFilteredRowModel(table);
      }
      if (table.options.manualFiltering || !table._getFilteredRowModel) {
        return table.getPreFilteredRowModel();
      }
      return table._getFilteredRowModel();
    };
  }
};
function shouldAutoRemoveFilter(filterFn, value, column) {
  return (filterFn && filterFn.autoRemove ? filterFn.autoRemove(value, column) : false) || typeof value === "undefined" || typeof value === "string" && !value;
}
const sum = (columnId, _leafRows, childRows) => {
  return childRows.reduce((sum2, next) => {
    const nextValue = next.getValue(columnId);
    return sum2 + (typeof nextValue === "number" ? nextValue : 0);
  }, 0);
};
const min = (columnId, _leafRows, childRows) => {
  let min2;
  childRows.forEach((row) => {
    const value = row.getValue(columnId);
    if (value != null && (min2 > value || min2 === void 0 && value >= value)) {
      min2 = value;
    }
  });
  return min2;
};
const max = (columnId, _leafRows, childRows) => {
  let max2;
  childRows.forEach((row) => {
    const value = row.getValue(columnId);
    if (value != null && (max2 < value || max2 === void 0 && value >= value)) {
      max2 = value;
    }
  });
  return max2;
};
const extent = (columnId, _leafRows, childRows) => {
  let min2;
  let max2;
  childRows.forEach((row) => {
    const value = row.getValue(columnId);
    if (value != null) {
      if (min2 === void 0) {
        if (value >= value) min2 = max2 = value;
      } else {
        if (min2 > value) min2 = value;
        if (max2 < value) max2 = value;
      }
    }
  });
  return [min2, max2];
};
const mean = (columnId, leafRows) => {
  let count2 = 0;
  let sum2 = 0;
  leafRows.forEach((row) => {
    let value = row.getValue(columnId);
    if (value != null && (value = +value) >= value) {
      ++count2, sum2 += value;
    }
  });
  if (count2) return sum2 / count2;
  return;
};
const median = (columnId, leafRows) => {
  if (!leafRows.length) {
    return;
  }
  const values = leafRows.map((row) => row.getValue(columnId));
  if (!isNumberArray(values)) {
    return;
  }
  if (values.length === 1) {
    return values[0];
  }
  const mid = Math.floor(values.length / 2);
  const nums = values.sort((a, b) => a - b);
  return values.length % 2 !== 0 ? nums[mid] : (nums[mid - 1] + nums[mid]) / 2;
};
const unique = (columnId, leafRows) => {
  return Array.from(new Set(leafRows.map((d) => d.getValue(columnId))).values());
};
const uniqueCount = (columnId, leafRows) => {
  return new Set(leafRows.map((d) => d.getValue(columnId))).size;
};
const count = (_columnId, leafRows) => {
  return leafRows.length;
};
const aggregationFns = {
  sum,
  min,
  max,
  extent,
  mean,
  median,
  unique,
  uniqueCount,
  count
};
const ColumnGrouping = {
  getDefaultColumnDef: () => {
    return {
      aggregatedCell: (props) => {
        var _toString, _props$getValue;
        return (_toString = (_props$getValue = props.getValue()) == null || _props$getValue.toString == null ? void 0 : _props$getValue.toString()) != null ? _toString : null;
      },
      aggregationFn: "auto"
    };
  },
  getInitialState: (state) => {
    return {
      grouping: [],
      ...state
    };
  },
  getDefaultOptions: (table) => {
    return {
      onGroupingChange: makeStateUpdater("grouping", table),
      groupedColumnMode: "reorder"
    };
  },
  createColumn: (column, table) => {
    column.toggleGrouping = () => {
      table.setGrouping((old) => {
        if (old != null && old.includes(column.id)) {
          return old.filter((d) => d !== column.id);
        }
        return [...old != null ? old : [], column.id];
      });
    };
    column.getCanGroup = () => {
      var _column$columnDef$ena, _table$options$enable;
      return ((_column$columnDef$ena = column.columnDef.enableGrouping) != null ? _column$columnDef$ena : true) && ((_table$options$enable = table.options.enableGrouping) != null ? _table$options$enable : true) && (!!column.accessorFn || !!column.columnDef.getGroupingValue);
    };
    column.getIsGrouped = () => {
      var _table$getState$group;
      return (_table$getState$group = table.getState().grouping) == null ? void 0 : _table$getState$group.includes(column.id);
    };
    column.getGroupedIndex = () => {
      var _table$getState$group2;
      return (_table$getState$group2 = table.getState().grouping) == null ? void 0 : _table$getState$group2.indexOf(column.id);
    };
    column.getToggleGroupingHandler = () => {
      const canGroup = column.getCanGroup();
      return () => {
        if (!canGroup) return;
        column.toggleGrouping();
      };
    };
    column.getAutoAggregationFn = () => {
      const firstRow = table.getCoreRowModel().flatRows[0];
      const value = firstRow == null ? void 0 : firstRow.getValue(column.id);
      if (typeof value === "number") {
        return aggregationFns.sum;
      }
      if (Object.prototype.toString.call(value) === "[object Date]") {
        return aggregationFns.extent;
      }
    };
    column.getAggregationFn = () => {
      var _table$options$aggreg, _table$options$aggreg2;
      if (!column) {
        throw new Error();
      }
      return isFunction(column.columnDef.aggregationFn) ? column.columnDef.aggregationFn : column.columnDef.aggregationFn === "auto" ? column.getAutoAggregationFn() : (_table$options$aggreg = (_table$options$aggreg2 = table.options.aggregationFns) == null ? void 0 : _table$options$aggreg2[column.columnDef.aggregationFn]) != null ? _table$options$aggreg : aggregationFns[column.columnDef.aggregationFn];
    };
  },
  createTable: (table) => {
    table.setGrouping = (updater) => table.options.onGroupingChange == null ? void 0 : table.options.onGroupingChange(updater);
    table.resetGrouping = (defaultState) => {
      var _table$initialState$g, _table$initialState;
      table.setGrouping(defaultState ? [] : (_table$initialState$g = (_table$initialState = table.initialState) == null ? void 0 : _table$initialState.grouping) != null ? _table$initialState$g : []);
    };
    table.getPreGroupedRowModel = () => table.getFilteredRowModel();
    table.getGroupedRowModel = () => {
      if (!table._getGroupedRowModel && table.options.getGroupedRowModel) {
        table._getGroupedRowModel = table.options.getGroupedRowModel(table);
      }
      if (table.options.manualGrouping || !table._getGroupedRowModel) {
        return table.getPreGroupedRowModel();
      }
      return table._getGroupedRowModel();
    };
  },
  createRow: (row, table) => {
    row.getIsGrouped = () => !!row.groupingColumnId;
    row.getGroupingValue = (columnId) => {
      if (row._groupingValuesCache.hasOwnProperty(columnId)) {
        return row._groupingValuesCache[columnId];
      }
      const column = table.getColumn(columnId);
      if (!(column != null && column.columnDef.getGroupingValue)) {
        return row.getValue(columnId);
      }
      row._groupingValuesCache[columnId] = column.columnDef.getGroupingValue(row.original);
      return row._groupingValuesCache[columnId];
    };
    row._groupingValuesCache = {};
  },
  createCell: (cell, column, row, table) => {
    cell.getIsGrouped = () => column.getIsGrouped() && column.id === row.groupingColumnId;
    cell.getIsPlaceholder = () => !cell.getIsGrouped() && column.getIsGrouped();
    cell.getIsAggregated = () => {
      var _row$subRows;
      return !cell.getIsGrouped() && !cell.getIsPlaceholder() && !!((_row$subRows = row.subRows) != null && _row$subRows.length);
    };
  }
};
function orderColumns(leafColumns, grouping, groupedColumnMode) {
  if (!(grouping != null && grouping.length) || !groupedColumnMode) {
    return leafColumns;
  }
  const nonGroupingColumns = leafColumns.filter((col) => !grouping.includes(col.id));
  if (groupedColumnMode === "remove") {
    return nonGroupingColumns;
  }
  const groupingColumns = grouping.map((g) => leafColumns.find((col) => col.id === g)).filter(Boolean);
  return [...groupingColumns, ...nonGroupingColumns];
}
const ColumnOrdering = {
  getInitialState: (state) => {
    return {
      columnOrder: [],
      ...state
    };
  },
  getDefaultOptions: (table) => {
    return {
      onColumnOrderChange: makeStateUpdater("columnOrder", table)
    };
  },
  createColumn: (column, table) => {
    column.getIndex = memo$1((position) => [_getVisibleLeafColumns(table, position)], (columns) => columns.findIndex((d) => d.id === column.id), getMemoOptions(table.options, "debugColumns"));
    column.getIsFirstColumn = (position) => {
      var _columns$;
      const columns = _getVisibleLeafColumns(table, position);
      return ((_columns$ = columns[0]) == null ? void 0 : _columns$.id) === column.id;
    };
    column.getIsLastColumn = (position) => {
      var _columns;
      const columns = _getVisibleLeafColumns(table, position);
      return ((_columns = columns[columns.length - 1]) == null ? void 0 : _columns.id) === column.id;
    };
  },
  createTable: (table) => {
    table.setColumnOrder = (updater) => table.options.onColumnOrderChange == null ? void 0 : table.options.onColumnOrderChange(updater);
    table.resetColumnOrder = (defaultState) => {
      var _table$initialState$c;
      table.setColumnOrder(defaultState ? [] : (_table$initialState$c = table.initialState.columnOrder) != null ? _table$initialState$c : []);
    };
    table._getOrderColumnsFn = memo$1(() => [table.getState().columnOrder, table.getState().grouping, table.options.groupedColumnMode], (columnOrder, grouping, groupedColumnMode) => (columns) => {
      let orderedColumns = [];
      if (!(columnOrder != null && columnOrder.length)) {
        orderedColumns = columns;
      } else {
        const columnOrderCopy = [...columnOrder];
        const columnsCopy = [...columns];
        while (columnsCopy.length && columnOrderCopy.length) {
          const targetColumnId = columnOrderCopy.shift();
          const foundIndex = columnsCopy.findIndex((d) => d.id === targetColumnId);
          if (foundIndex > -1) {
            orderedColumns.push(columnsCopy.splice(foundIndex, 1)[0]);
          }
        }
        orderedColumns = [...orderedColumns, ...columnsCopy];
      }
      return orderColumns(orderedColumns, grouping, groupedColumnMode);
    }, getMemoOptions(table.options, "debugTable"));
  }
};
const getDefaultColumnPinningState = () => ({
  left: [],
  right: []
});
const ColumnPinning = {
  getInitialState: (state) => {
    return {
      columnPinning: getDefaultColumnPinningState(),
      ...state
    };
  },
  getDefaultOptions: (table) => {
    return {
      onColumnPinningChange: makeStateUpdater("columnPinning", table)
    };
  },
  createColumn: (column, table) => {
    column.pin = (position) => {
      const columnIds = column.getLeafColumns().map((d) => d.id).filter(Boolean);
      table.setColumnPinning((old) => {
        var _old$left3, _old$right3;
        if (position === "right") {
          var _old$left, _old$right;
          return {
            left: ((_old$left = old == null ? void 0 : old.left) != null ? _old$left : []).filter((d) => !(columnIds != null && columnIds.includes(d))),
            right: [...((_old$right = old == null ? void 0 : old.right) != null ? _old$right : []).filter((d) => !(columnIds != null && columnIds.includes(d))), ...columnIds]
          };
        }
        if (position === "left") {
          var _old$left2, _old$right2;
          return {
            left: [...((_old$left2 = old == null ? void 0 : old.left) != null ? _old$left2 : []).filter((d) => !(columnIds != null && columnIds.includes(d))), ...columnIds],
            right: ((_old$right2 = old == null ? void 0 : old.right) != null ? _old$right2 : []).filter((d) => !(columnIds != null && columnIds.includes(d)))
          };
        }
        return {
          left: ((_old$left3 = old == null ? void 0 : old.left) != null ? _old$left3 : []).filter((d) => !(columnIds != null && columnIds.includes(d))),
          right: ((_old$right3 = old == null ? void 0 : old.right) != null ? _old$right3 : []).filter((d) => !(columnIds != null && columnIds.includes(d)))
        };
      });
    };
    column.getCanPin = () => {
      const leafColumns = column.getLeafColumns();
      return leafColumns.some((d) => {
        var _d$columnDef$enablePi, _ref, _table$options$enable;
        return ((_d$columnDef$enablePi = d.columnDef.enablePinning) != null ? _d$columnDef$enablePi : true) && ((_ref = (_table$options$enable = table.options.enableColumnPinning) != null ? _table$options$enable : table.options.enablePinning) != null ? _ref : true);
      });
    };
    column.getIsPinned = () => {
      const leafColumnIds = column.getLeafColumns().map((d) => d.id);
      const {
        left,
        right
      } = table.getState().columnPinning;
      const isLeft = leafColumnIds.some((d) => left == null ? void 0 : left.includes(d));
      const isRight = leafColumnIds.some((d) => right == null ? void 0 : right.includes(d));
      return isLeft ? "left" : isRight ? "right" : false;
    };
    column.getPinnedIndex = () => {
      var _table$getState$colum, _table$getState$colum2;
      const position = column.getIsPinned();
      return position ? (_table$getState$colum = (_table$getState$colum2 = table.getState().columnPinning) == null || (_table$getState$colum2 = _table$getState$colum2[position]) == null ? void 0 : _table$getState$colum2.indexOf(column.id)) != null ? _table$getState$colum : -1 : 0;
    };
  },
  createRow: (row, table) => {
    row.getCenterVisibleCells = memo$1(() => [row._getAllVisibleCells(), table.getState().columnPinning.left, table.getState().columnPinning.right], (allCells, left, right) => {
      const leftAndRight = [...left != null ? left : [], ...right != null ? right : []];
      return allCells.filter((d) => !leftAndRight.includes(d.column.id));
    }, getMemoOptions(table.options, "debugRows"));
    row.getLeftVisibleCells = memo$1(() => [row._getAllVisibleCells(), table.getState().columnPinning.left], (allCells, left) => {
      const cells = (left != null ? left : []).map((columnId) => allCells.find((cell) => cell.column.id === columnId)).filter(Boolean).map((d) => ({
        ...d,
        position: "left"
      }));
      return cells;
    }, getMemoOptions(table.options, "debugRows"));
    row.getRightVisibleCells = memo$1(() => [row._getAllVisibleCells(), table.getState().columnPinning.right], (allCells, right) => {
      const cells = (right != null ? right : []).map((columnId) => allCells.find((cell) => cell.column.id === columnId)).filter(Boolean).map((d) => ({
        ...d,
        position: "right"
      }));
      return cells;
    }, getMemoOptions(table.options, "debugRows"));
  },
  createTable: (table) => {
    table.setColumnPinning = (updater) => table.options.onColumnPinningChange == null ? void 0 : table.options.onColumnPinningChange(updater);
    table.resetColumnPinning = (defaultState) => {
      var _table$initialState$c, _table$initialState;
      return table.setColumnPinning(defaultState ? getDefaultColumnPinningState() : (_table$initialState$c = (_table$initialState = table.initialState) == null ? void 0 : _table$initialState.columnPinning) != null ? _table$initialState$c : getDefaultColumnPinningState());
    };
    table.getIsSomeColumnsPinned = (position) => {
      var _pinningState$positio;
      const pinningState = table.getState().columnPinning;
      if (!position) {
        var _pinningState$left, _pinningState$right;
        return Boolean(((_pinningState$left = pinningState.left) == null ? void 0 : _pinningState$left.length) || ((_pinningState$right = pinningState.right) == null ? void 0 : _pinningState$right.length));
      }
      return Boolean((_pinningState$positio = pinningState[position]) == null ? void 0 : _pinningState$positio.length);
    };
    table.getLeftLeafColumns = memo$1(() => [table.getAllLeafColumns(), table.getState().columnPinning.left], (allColumns, left) => {
      return (left != null ? left : []).map((columnId) => allColumns.find((column) => column.id === columnId)).filter(Boolean);
    }, getMemoOptions(table.options, "debugColumns"));
    table.getRightLeafColumns = memo$1(() => [table.getAllLeafColumns(), table.getState().columnPinning.right], (allColumns, right) => {
      return (right != null ? right : []).map((columnId) => allColumns.find((column) => column.id === columnId)).filter(Boolean);
    }, getMemoOptions(table.options, "debugColumns"));
    table.getCenterLeafColumns = memo$1(() => [table.getAllLeafColumns(), table.getState().columnPinning.left, table.getState().columnPinning.right], (allColumns, left, right) => {
      const leftAndRight = [...left != null ? left : [], ...right != null ? right : []];
      return allColumns.filter((d) => !leftAndRight.includes(d.id));
    }, getMemoOptions(table.options, "debugColumns"));
  }
};
function safelyAccessDocument(_document) {
  return _document || (typeof document !== "undefined" ? document : null);
}
const defaultColumnSizing = {
  size: 150,
  minSize: 20,
  maxSize: Number.MAX_SAFE_INTEGER
};
const getDefaultColumnSizingInfoState = () => ({
  startOffset: null,
  startSize: null,
  deltaOffset: null,
  deltaPercentage: null,
  isResizingColumn: false,
  columnSizingStart: []
});
const ColumnSizing = {
  getDefaultColumnDef: () => {
    return defaultColumnSizing;
  },
  getInitialState: (state) => {
    return {
      columnSizing: {},
      columnSizingInfo: getDefaultColumnSizingInfoState(),
      ...state
    };
  },
  getDefaultOptions: (table) => {
    return {
      columnResizeMode: "onEnd",
      columnResizeDirection: "ltr",
      onColumnSizingChange: makeStateUpdater("columnSizing", table),
      onColumnSizingInfoChange: makeStateUpdater("columnSizingInfo", table)
    };
  },
  createColumn: (column, table) => {
    column.getSize = () => {
      var _column$columnDef$min, _ref, _column$columnDef$max;
      const columnSize = table.getState().columnSizing[column.id];
      return Math.min(Math.max((_column$columnDef$min = column.columnDef.minSize) != null ? _column$columnDef$min : defaultColumnSizing.minSize, (_ref = columnSize != null ? columnSize : column.columnDef.size) != null ? _ref : defaultColumnSizing.size), (_column$columnDef$max = column.columnDef.maxSize) != null ? _column$columnDef$max : defaultColumnSizing.maxSize);
    };
    column.getStart = memo$1((position) => [position, _getVisibleLeafColumns(table, position), table.getState().columnSizing], (position, columns) => columns.slice(0, column.getIndex(position)).reduce((sum2, column2) => sum2 + column2.getSize(), 0), getMemoOptions(table.options, "debugColumns"));
    column.getAfter = memo$1((position) => [position, _getVisibleLeafColumns(table, position), table.getState().columnSizing], (position, columns) => columns.slice(column.getIndex(position) + 1).reduce((sum2, column2) => sum2 + column2.getSize(), 0), getMemoOptions(table.options, "debugColumns"));
    column.resetSize = () => {
      table.setColumnSizing((_ref2) => {
        let {
          [column.id]: _,
          ...rest
        } = _ref2;
        return rest;
      });
    };
    column.getCanResize = () => {
      var _column$columnDef$ena, _table$options$enable;
      return ((_column$columnDef$ena = column.columnDef.enableResizing) != null ? _column$columnDef$ena : true) && ((_table$options$enable = table.options.enableColumnResizing) != null ? _table$options$enable : true);
    };
    column.getIsResizing = () => {
      return table.getState().columnSizingInfo.isResizingColumn === column.id;
    };
  },
  createHeader: (header, table) => {
    header.getSize = () => {
      let sum2 = 0;
      const recurse = (header2) => {
        if (header2.subHeaders.length) {
          header2.subHeaders.forEach(recurse);
        } else {
          var _header$column$getSiz;
          sum2 += (_header$column$getSiz = header2.column.getSize()) != null ? _header$column$getSiz : 0;
        }
      };
      recurse(header);
      return sum2;
    };
    header.getStart = () => {
      if (header.index > 0) {
        const prevSiblingHeader = header.headerGroup.headers[header.index - 1];
        return prevSiblingHeader.getStart() + prevSiblingHeader.getSize();
      }
      return 0;
    };
    header.getResizeHandler = (_contextDocument) => {
      const column = table.getColumn(header.column.id);
      const canResize = column == null ? void 0 : column.getCanResize();
      return (e) => {
        if (!column || !canResize) {
          return;
        }
        e.persist == null || e.persist();
        if (isTouchStartEvent(e)) {
          if (e.touches && e.touches.length > 1) {
            return;
          }
        }
        const startSize = header.getSize();
        const columnSizingStart = header ? header.getLeafHeaders().map((d) => [d.column.id, d.column.getSize()]) : [[column.id, column.getSize()]];
        const clientX = isTouchStartEvent(e) ? Math.round(e.touches[0].clientX) : e.clientX;
        const newColumnSizing = {};
        const updateOffset = (eventType, clientXPos) => {
          if (typeof clientXPos !== "number") {
            return;
          }
          table.setColumnSizingInfo((old) => {
            var _old$startOffset, _old$startSize;
            const deltaDirection = table.options.columnResizeDirection === "rtl" ? -1 : 1;
            const deltaOffset = (clientXPos - ((_old$startOffset = old == null ? void 0 : old.startOffset) != null ? _old$startOffset : 0)) * deltaDirection;
            const deltaPercentage = Math.max(deltaOffset / ((_old$startSize = old == null ? void 0 : old.startSize) != null ? _old$startSize : 0), -0.999999);
            old.columnSizingStart.forEach((_ref3) => {
              let [columnId, headerSize] = _ref3;
              newColumnSizing[columnId] = Math.round(Math.max(headerSize + headerSize * deltaPercentage, 0) * 100) / 100;
            });
            return {
              ...old,
              deltaOffset,
              deltaPercentage
            };
          });
          if (table.options.columnResizeMode === "onChange" || eventType === "end") {
            table.setColumnSizing((old) => ({
              ...old,
              ...newColumnSizing
            }));
          }
        };
        const onMove = (clientXPos) => updateOffset("move", clientXPos);
        const onEnd = (clientXPos) => {
          updateOffset("end", clientXPos);
          table.setColumnSizingInfo((old) => ({
            ...old,
            isResizingColumn: false,
            startOffset: null,
            startSize: null,
            deltaOffset: null,
            deltaPercentage: null,
            columnSizingStart: []
          }));
        };
        const contextDocument = safelyAccessDocument(_contextDocument);
        const mouseEvents = {
          moveHandler: (e2) => onMove(e2.clientX),
          upHandler: (e2) => {
            contextDocument == null || contextDocument.removeEventListener("mousemove", mouseEvents.moveHandler);
            contextDocument == null || contextDocument.removeEventListener("mouseup", mouseEvents.upHandler);
            onEnd(e2.clientX);
          }
        };
        const touchEvents = {
          moveHandler: (e2) => {
            if (e2.cancelable) {
              e2.preventDefault();
              e2.stopPropagation();
            }
            onMove(e2.touches[0].clientX);
            return false;
          },
          upHandler: (e2) => {
            var _e$touches$;
            contextDocument == null || contextDocument.removeEventListener("touchmove", touchEvents.moveHandler);
            contextDocument == null || contextDocument.removeEventListener("touchend", touchEvents.upHandler);
            if (e2.cancelable) {
              e2.preventDefault();
              e2.stopPropagation();
            }
            onEnd((_e$touches$ = e2.touches[0]) == null ? void 0 : _e$touches$.clientX);
          }
        };
        const passiveIfSupported = passiveEventSupported() ? {
          passive: false
        } : false;
        if (isTouchStartEvent(e)) {
          contextDocument == null || contextDocument.addEventListener("touchmove", touchEvents.moveHandler, passiveIfSupported);
          contextDocument == null || contextDocument.addEventListener("touchend", touchEvents.upHandler, passiveIfSupported);
        } else {
          contextDocument == null || contextDocument.addEventListener("mousemove", mouseEvents.moveHandler, passiveIfSupported);
          contextDocument == null || contextDocument.addEventListener("mouseup", mouseEvents.upHandler, passiveIfSupported);
        }
        table.setColumnSizingInfo((old) => ({
          ...old,
          startOffset: clientX,
          startSize,
          deltaOffset: 0,
          deltaPercentage: 0,
          columnSizingStart,
          isResizingColumn: column.id
        }));
      };
    };
  },
  createTable: (table) => {
    table.setColumnSizing = (updater) => table.options.onColumnSizingChange == null ? void 0 : table.options.onColumnSizingChange(updater);
    table.setColumnSizingInfo = (updater) => table.options.onColumnSizingInfoChange == null ? void 0 : table.options.onColumnSizingInfoChange(updater);
    table.resetColumnSizing = (defaultState) => {
      var _table$initialState$c;
      table.setColumnSizing(defaultState ? {} : (_table$initialState$c = table.initialState.columnSizing) != null ? _table$initialState$c : {});
    };
    table.resetHeaderSizeInfo = (defaultState) => {
      var _table$initialState$c2;
      table.setColumnSizingInfo(defaultState ? getDefaultColumnSizingInfoState() : (_table$initialState$c2 = table.initialState.columnSizingInfo) != null ? _table$initialState$c2 : getDefaultColumnSizingInfoState());
    };
    table.getTotalSize = () => {
      var _table$getHeaderGroup, _table$getHeaderGroup2;
      return (_table$getHeaderGroup = (_table$getHeaderGroup2 = table.getHeaderGroups()[0]) == null ? void 0 : _table$getHeaderGroup2.headers.reduce((sum2, header) => {
        return sum2 + header.getSize();
      }, 0)) != null ? _table$getHeaderGroup : 0;
    };
    table.getLeftTotalSize = () => {
      var _table$getLeftHeaderG, _table$getLeftHeaderG2;
      return (_table$getLeftHeaderG = (_table$getLeftHeaderG2 = table.getLeftHeaderGroups()[0]) == null ? void 0 : _table$getLeftHeaderG2.headers.reduce((sum2, header) => {
        return sum2 + header.getSize();
      }, 0)) != null ? _table$getLeftHeaderG : 0;
    };
    table.getCenterTotalSize = () => {
      var _table$getCenterHeade, _table$getCenterHeade2;
      return (_table$getCenterHeade = (_table$getCenterHeade2 = table.getCenterHeaderGroups()[0]) == null ? void 0 : _table$getCenterHeade2.headers.reduce((sum2, header) => {
        return sum2 + header.getSize();
      }, 0)) != null ? _table$getCenterHeade : 0;
    };
    table.getRightTotalSize = () => {
      var _table$getRightHeader, _table$getRightHeader2;
      return (_table$getRightHeader = (_table$getRightHeader2 = table.getRightHeaderGroups()[0]) == null ? void 0 : _table$getRightHeader2.headers.reduce((sum2, header) => {
        return sum2 + header.getSize();
      }, 0)) != null ? _table$getRightHeader : 0;
    };
  }
};
let passiveSupported = null;
function passiveEventSupported() {
  if (typeof passiveSupported === "boolean") return passiveSupported;
  let supported = false;
  try {
    const options = {
      get passive() {
        supported = true;
        return false;
      }
    };
    const noop2 = () => {
    };
    window.addEventListener("test", noop2, options);
    window.removeEventListener("test", noop2);
  } catch (err) {
    supported = false;
  }
  passiveSupported = supported;
  return passiveSupported;
}
function isTouchStartEvent(e) {
  return e.type === "touchstart";
}
const ColumnVisibility = {
  getInitialState: (state) => {
    return {
      columnVisibility: {},
      ...state
    };
  },
  getDefaultOptions: (table) => {
    return {
      onColumnVisibilityChange: makeStateUpdater("columnVisibility", table)
    };
  },
  createColumn: (column, table) => {
    column.toggleVisibility = (value) => {
      if (column.getCanHide()) {
        table.setColumnVisibility((old) => ({
          ...old,
          [column.id]: value != null ? value : !column.getIsVisible()
        }));
      }
    };
    column.getIsVisible = () => {
      var _ref, _table$getState$colum;
      const childColumns = column.columns;
      return (_ref = childColumns.length ? childColumns.some((c) => c.getIsVisible()) : (_table$getState$colum = table.getState().columnVisibility) == null ? void 0 : _table$getState$colum[column.id]) != null ? _ref : true;
    };
    column.getCanHide = () => {
      var _column$columnDef$ena, _table$options$enable;
      return ((_column$columnDef$ena = column.columnDef.enableHiding) != null ? _column$columnDef$ena : true) && ((_table$options$enable = table.options.enableHiding) != null ? _table$options$enable : true);
    };
    column.getToggleVisibilityHandler = () => {
      return (e) => {
        column.toggleVisibility == null || column.toggleVisibility(e.target.checked);
      };
    };
  },
  createRow: (row, table) => {
    row._getAllVisibleCells = memo$1(() => [row.getAllCells(), table.getState().columnVisibility], (cells) => {
      return cells.filter((cell) => cell.column.getIsVisible());
    }, getMemoOptions(table.options, "debugRows"));
    row.getVisibleCells = memo$1(() => [row.getLeftVisibleCells(), row.getCenterVisibleCells(), row.getRightVisibleCells()], (left, center, right) => [...left, ...center, ...right], getMemoOptions(table.options, "debugRows"));
  },
  createTable: (table) => {
    const makeVisibleColumnsMethod = (key, getColumns) => {
      return memo$1(() => [getColumns(), getColumns().filter((d) => d.getIsVisible()).map((d) => d.id).join("_")], (columns) => {
        return columns.filter((d) => d.getIsVisible == null ? void 0 : d.getIsVisible());
      }, getMemoOptions(table.options, "debugColumns"));
    };
    table.getVisibleFlatColumns = makeVisibleColumnsMethod("getVisibleFlatColumns", () => table.getAllFlatColumns());
    table.getVisibleLeafColumns = makeVisibleColumnsMethod("getVisibleLeafColumns", () => table.getAllLeafColumns());
    table.getLeftVisibleLeafColumns = makeVisibleColumnsMethod("getLeftVisibleLeafColumns", () => table.getLeftLeafColumns());
    table.getRightVisibleLeafColumns = makeVisibleColumnsMethod("getRightVisibleLeafColumns", () => table.getRightLeafColumns());
    table.getCenterVisibleLeafColumns = makeVisibleColumnsMethod("getCenterVisibleLeafColumns", () => table.getCenterLeafColumns());
    table.setColumnVisibility = (updater) => table.options.onColumnVisibilityChange == null ? void 0 : table.options.onColumnVisibilityChange(updater);
    table.resetColumnVisibility = (defaultState) => {
      var _table$initialState$c;
      table.setColumnVisibility(defaultState ? {} : (_table$initialState$c = table.initialState.columnVisibility) != null ? _table$initialState$c : {});
    };
    table.toggleAllColumnsVisible = (value) => {
      var _value;
      value = (_value = value) != null ? _value : !table.getIsAllColumnsVisible();
      table.setColumnVisibility(table.getAllLeafColumns().reduce((obj, column) => ({
        ...obj,
        [column.id]: !value ? !(column.getCanHide != null && column.getCanHide()) : value
      }), {}));
    };
    table.getIsAllColumnsVisible = () => !table.getAllLeafColumns().some((column) => !(column.getIsVisible != null && column.getIsVisible()));
    table.getIsSomeColumnsVisible = () => table.getAllLeafColumns().some((column) => column.getIsVisible == null ? void 0 : column.getIsVisible());
    table.getToggleAllColumnsVisibilityHandler = () => {
      return (e) => {
        var _target;
        table.toggleAllColumnsVisible((_target = e.target) == null ? void 0 : _target.checked);
      };
    };
  }
};
function _getVisibleLeafColumns(table, position) {
  return !position ? table.getVisibleLeafColumns() : position === "center" ? table.getCenterVisibleLeafColumns() : position === "left" ? table.getLeftVisibleLeafColumns() : table.getRightVisibleLeafColumns();
}
const GlobalFaceting = {
  createTable: (table) => {
    table._getGlobalFacetedRowModel = table.options.getFacetedRowModel && table.options.getFacetedRowModel(table, "__global__");
    table.getGlobalFacetedRowModel = () => {
      if (table.options.manualFiltering || !table._getGlobalFacetedRowModel) {
        return table.getPreFilteredRowModel();
      }
      return table._getGlobalFacetedRowModel();
    };
    table._getGlobalFacetedUniqueValues = table.options.getFacetedUniqueValues && table.options.getFacetedUniqueValues(table, "__global__");
    table.getGlobalFacetedUniqueValues = () => {
      if (!table._getGlobalFacetedUniqueValues) {
        return /* @__PURE__ */ new Map();
      }
      return table._getGlobalFacetedUniqueValues();
    };
    table._getGlobalFacetedMinMaxValues = table.options.getFacetedMinMaxValues && table.options.getFacetedMinMaxValues(table, "__global__");
    table.getGlobalFacetedMinMaxValues = () => {
      if (!table._getGlobalFacetedMinMaxValues) {
        return;
      }
      return table._getGlobalFacetedMinMaxValues();
    };
  }
};
const GlobalFiltering = {
  getInitialState: (state) => {
    return {
      globalFilter: void 0,
      ...state
    };
  },
  getDefaultOptions: (table) => {
    return {
      onGlobalFilterChange: makeStateUpdater("globalFilter", table),
      globalFilterFn: "auto",
      getColumnCanGlobalFilter: (column) => {
        var _table$getCoreRowMode;
        const value = (_table$getCoreRowMode = table.getCoreRowModel().flatRows[0]) == null || (_table$getCoreRowMode = _table$getCoreRowMode._getAllCellsByColumnId()[column.id]) == null ? void 0 : _table$getCoreRowMode.getValue();
        return typeof value === "string" || typeof value === "number";
      }
    };
  },
  createColumn: (column, table) => {
    column.getCanGlobalFilter = () => {
      var _column$columnDef$ena, _table$options$enable, _table$options$enable2, _table$options$getCol;
      return ((_column$columnDef$ena = column.columnDef.enableGlobalFilter) != null ? _column$columnDef$ena : true) && ((_table$options$enable = table.options.enableGlobalFilter) != null ? _table$options$enable : true) && ((_table$options$enable2 = table.options.enableFilters) != null ? _table$options$enable2 : true) && ((_table$options$getCol = table.options.getColumnCanGlobalFilter == null ? void 0 : table.options.getColumnCanGlobalFilter(column)) != null ? _table$options$getCol : true) && !!column.accessorFn;
    };
  },
  createTable: (table) => {
    table.getGlobalAutoFilterFn = () => {
      return filterFns.includesString;
    };
    table.getGlobalFilterFn = () => {
      var _table$options$filter, _table$options$filter2;
      const {
        globalFilterFn
      } = table.options;
      return isFunction(globalFilterFn) ? globalFilterFn : globalFilterFn === "auto" ? table.getGlobalAutoFilterFn() : (_table$options$filter = (_table$options$filter2 = table.options.filterFns) == null ? void 0 : _table$options$filter2[globalFilterFn]) != null ? _table$options$filter : filterFns[globalFilterFn];
    };
    table.setGlobalFilter = (updater) => {
      table.options.onGlobalFilterChange == null || table.options.onGlobalFilterChange(updater);
    };
    table.resetGlobalFilter = (defaultState) => {
      table.setGlobalFilter(defaultState ? void 0 : table.initialState.globalFilter);
    };
  }
};
const RowExpanding = {
  getInitialState: (state) => {
    return {
      expanded: {},
      ...state
    };
  },
  getDefaultOptions: (table) => {
    return {
      onExpandedChange: makeStateUpdater("expanded", table),
      paginateExpandedRows: true
    };
  },
  createTable: (table) => {
    let registered = false;
    let queued = false;
    table._autoResetExpanded = () => {
      var _ref, _table$options$autoRe;
      if (!registered) {
        table._queue(() => {
          registered = true;
        });
        return;
      }
      if ((_ref = (_table$options$autoRe = table.options.autoResetAll) != null ? _table$options$autoRe : table.options.autoResetExpanded) != null ? _ref : !table.options.manualExpanding) {
        if (queued) return;
        queued = true;
        table._queue(() => {
          table.resetExpanded();
          queued = false;
        });
      }
    };
    table.setExpanded = (updater) => table.options.onExpandedChange == null ? void 0 : table.options.onExpandedChange(updater);
    table.toggleAllRowsExpanded = (expanded) => {
      if (expanded != null ? expanded : !table.getIsAllRowsExpanded()) {
        table.setExpanded(true);
      } else {
        table.setExpanded({});
      }
    };
    table.resetExpanded = (defaultState) => {
      var _table$initialState$e, _table$initialState;
      table.setExpanded(defaultState ? {} : (_table$initialState$e = (_table$initialState = table.initialState) == null ? void 0 : _table$initialState.expanded) != null ? _table$initialState$e : {});
    };
    table.getCanSomeRowsExpand = () => {
      return table.getPrePaginationRowModel().flatRows.some((row) => row.getCanExpand());
    };
    table.getToggleAllRowsExpandedHandler = () => {
      return (e) => {
        e.persist == null || e.persist();
        table.toggleAllRowsExpanded();
      };
    };
    table.getIsSomeRowsExpanded = () => {
      const expanded = table.getState().expanded;
      return expanded === true || Object.values(expanded).some(Boolean);
    };
    table.getIsAllRowsExpanded = () => {
      const expanded = table.getState().expanded;
      if (typeof expanded === "boolean") {
        return expanded === true;
      }
      if (!Object.keys(expanded).length) {
        return false;
      }
      if (table.getRowModel().flatRows.some((row) => !row.getIsExpanded())) {
        return false;
      }
      return true;
    };
    table.getExpandedDepth = () => {
      let maxDepth = 0;
      const rowIds = table.getState().expanded === true ? Object.keys(table.getRowModel().rowsById) : Object.keys(table.getState().expanded);
      rowIds.forEach((id) => {
        const splitId = id.split(".");
        maxDepth = Math.max(maxDepth, splitId.length);
      });
      return maxDepth;
    };
    table.getPreExpandedRowModel = () => table.getSortedRowModel();
    table.getExpandedRowModel = () => {
      if (!table._getExpandedRowModel && table.options.getExpandedRowModel) {
        table._getExpandedRowModel = table.options.getExpandedRowModel(table);
      }
      if (table.options.manualExpanding || !table._getExpandedRowModel) {
        return table.getPreExpandedRowModel();
      }
      return table._getExpandedRowModel();
    };
  },
  createRow: (row, table) => {
    row.toggleExpanded = (expanded) => {
      table.setExpanded((old) => {
        var _expanded;
        const exists = old === true ? true : !!(old != null && old[row.id]);
        let oldExpanded = {};
        if (old === true) {
          Object.keys(table.getRowModel().rowsById).forEach((rowId) => {
            oldExpanded[rowId] = true;
          });
        } else {
          oldExpanded = old;
        }
        expanded = (_expanded = expanded) != null ? _expanded : !exists;
        if (!exists && expanded) {
          return {
            ...oldExpanded,
            [row.id]: true
          };
        }
        if (exists && !expanded) {
          const {
            [row.id]: _,
            ...rest
          } = oldExpanded;
          return rest;
        }
        return old;
      });
    };
    row.getIsExpanded = () => {
      var _table$options$getIsR;
      const expanded = table.getState().expanded;
      return !!((_table$options$getIsR = table.options.getIsRowExpanded == null ? void 0 : table.options.getIsRowExpanded(row)) != null ? _table$options$getIsR : expanded === true || (expanded == null ? void 0 : expanded[row.id]));
    };
    row.getCanExpand = () => {
      var _table$options$getRow, _table$options$enable, _row$subRows;
      return (_table$options$getRow = table.options.getRowCanExpand == null ? void 0 : table.options.getRowCanExpand(row)) != null ? _table$options$getRow : ((_table$options$enable = table.options.enableExpanding) != null ? _table$options$enable : true) && !!((_row$subRows = row.subRows) != null && _row$subRows.length);
    };
    row.getIsAllParentsExpanded = () => {
      let isFullyExpanded = true;
      let currentRow = row;
      while (isFullyExpanded && currentRow.parentId) {
        currentRow = table.getRow(currentRow.parentId, true);
        isFullyExpanded = currentRow.getIsExpanded();
      }
      return isFullyExpanded;
    };
    row.getToggleExpandedHandler = () => {
      const canExpand = row.getCanExpand();
      return () => {
        if (!canExpand) return;
        row.toggleExpanded();
      };
    };
  }
};
const defaultPageIndex = 0;
const defaultPageSize = 10;
const getDefaultPaginationState = () => ({
  pageIndex: defaultPageIndex,
  pageSize: defaultPageSize
});
const RowPagination = {
  getInitialState: (state) => {
    return {
      ...state,
      pagination: {
        ...getDefaultPaginationState(),
        ...state == null ? void 0 : state.pagination
      }
    };
  },
  getDefaultOptions: (table) => {
    return {
      onPaginationChange: makeStateUpdater("pagination", table)
    };
  },
  createTable: (table) => {
    let registered = false;
    let queued = false;
    table._autoResetPageIndex = () => {
      var _ref, _table$options$autoRe;
      if (!registered) {
        table._queue(() => {
          registered = true;
        });
        return;
      }
      if ((_ref = (_table$options$autoRe = table.options.autoResetAll) != null ? _table$options$autoRe : table.options.autoResetPageIndex) != null ? _ref : !table.options.manualPagination) {
        if (queued) return;
        queued = true;
        table._queue(() => {
          table.resetPageIndex();
          queued = false;
        });
      }
    };
    table.setPagination = (updater) => {
      const safeUpdater = (old) => {
        let newState = functionalUpdate(updater, old);
        return newState;
      };
      return table.options.onPaginationChange == null ? void 0 : table.options.onPaginationChange(safeUpdater);
    };
    table.resetPagination = (defaultState) => {
      var _table$initialState$p;
      table.setPagination(defaultState ? getDefaultPaginationState() : (_table$initialState$p = table.initialState.pagination) != null ? _table$initialState$p : getDefaultPaginationState());
    };
    table.setPageIndex = (updater) => {
      table.setPagination((old) => {
        let pageIndex = functionalUpdate(updater, old.pageIndex);
        const maxPageIndex = typeof table.options.pageCount === "undefined" || table.options.pageCount === -1 ? Number.MAX_SAFE_INTEGER : table.options.pageCount - 1;
        pageIndex = Math.max(0, Math.min(pageIndex, maxPageIndex));
        return {
          ...old,
          pageIndex
        };
      });
    };
    table.resetPageIndex = (defaultState) => {
      var _table$initialState$p2, _table$initialState;
      table.setPageIndex(defaultState ? defaultPageIndex : (_table$initialState$p2 = (_table$initialState = table.initialState) == null || (_table$initialState = _table$initialState.pagination) == null ? void 0 : _table$initialState.pageIndex) != null ? _table$initialState$p2 : defaultPageIndex);
    };
    table.resetPageSize = (defaultState) => {
      var _table$initialState$p3, _table$initialState2;
      table.setPageSize(defaultState ? defaultPageSize : (_table$initialState$p3 = (_table$initialState2 = table.initialState) == null || (_table$initialState2 = _table$initialState2.pagination) == null ? void 0 : _table$initialState2.pageSize) != null ? _table$initialState$p3 : defaultPageSize);
    };
    table.setPageSize = (updater) => {
      table.setPagination((old) => {
        const pageSize = Math.max(1, functionalUpdate(updater, old.pageSize));
        const topRowIndex = old.pageSize * old.pageIndex;
        const pageIndex = Math.floor(topRowIndex / pageSize);
        return {
          ...old,
          pageIndex,
          pageSize
        };
      });
    };
    table.setPageCount = (updater) => table.setPagination((old) => {
      var _table$options$pageCo;
      let newPageCount = functionalUpdate(updater, (_table$options$pageCo = table.options.pageCount) != null ? _table$options$pageCo : -1);
      if (typeof newPageCount === "number") {
        newPageCount = Math.max(-1, newPageCount);
      }
      return {
        ...old,
        pageCount: newPageCount
      };
    });
    table.getPageOptions = memo$1(() => [table.getPageCount()], (pageCount) => {
      let pageOptions = [];
      if (pageCount && pageCount > 0) {
        pageOptions = [...new Array(pageCount)].fill(null).map((_, i) => i);
      }
      return pageOptions;
    }, getMemoOptions(table.options, "debugTable"));
    table.getCanPreviousPage = () => table.getState().pagination.pageIndex > 0;
    table.getCanNextPage = () => {
      const {
        pageIndex
      } = table.getState().pagination;
      const pageCount = table.getPageCount();
      if (pageCount === -1) {
        return true;
      }
      if (pageCount === 0) {
        return false;
      }
      return pageIndex < pageCount - 1;
    };
    table.previousPage = () => {
      return table.setPageIndex((old) => old - 1);
    };
    table.nextPage = () => {
      return table.setPageIndex((old) => {
        return old + 1;
      });
    };
    table.firstPage = () => {
      return table.setPageIndex(0);
    };
    table.lastPage = () => {
      return table.setPageIndex(table.getPageCount() - 1);
    };
    table.getPrePaginationRowModel = () => table.getExpandedRowModel();
    table.getPaginationRowModel = () => {
      if (!table._getPaginationRowModel && table.options.getPaginationRowModel) {
        table._getPaginationRowModel = table.options.getPaginationRowModel(table);
      }
      if (table.options.manualPagination || !table._getPaginationRowModel) {
        return table.getPrePaginationRowModel();
      }
      return table._getPaginationRowModel();
    };
    table.getPageCount = () => {
      var _table$options$pageCo2;
      return (_table$options$pageCo2 = table.options.pageCount) != null ? _table$options$pageCo2 : Math.ceil(table.getRowCount() / table.getState().pagination.pageSize);
    };
    table.getRowCount = () => {
      var _table$options$rowCou;
      return (_table$options$rowCou = table.options.rowCount) != null ? _table$options$rowCou : table.getPrePaginationRowModel().rows.length;
    };
  }
};
const getDefaultRowPinningState = () => ({
  top: [],
  bottom: []
});
const RowPinning = {
  getInitialState: (state) => {
    return {
      rowPinning: getDefaultRowPinningState(),
      ...state
    };
  },
  getDefaultOptions: (table) => {
    return {
      onRowPinningChange: makeStateUpdater("rowPinning", table)
    };
  },
  createRow: (row, table) => {
    row.pin = (position, includeLeafRows, includeParentRows) => {
      const leafRowIds = includeLeafRows ? row.getLeafRows().map((_ref) => {
        let {
          id
        } = _ref;
        return id;
      }) : [];
      const parentRowIds = includeParentRows ? row.getParentRows().map((_ref2) => {
        let {
          id
        } = _ref2;
        return id;
      }) : [];
      const rowIds = /* @__PURE__ */ new Set([...parentRowIds, row.id, ...leafRowIds]);
      table.setRowPinning((old) => {
        var _old$top3, _old$bottom3;
        if (position === "bottom") {
          var _old$top, _old$bottom;
          return {
            top: ((_old$top = old == null ? void 0 : old.top) != null ? _old$top : []).filter((d) => !(rowIds != null && rowIds.has(d))),
            bottom: [...((_old$bottom = old == null ? void 0 : old.bottom) != null ? _old$bottom : []).filter((d) => !(rowIds != null && rowIds.has(d))), ...Array.from(rowIds)]
          };
        }
        if (position === "top") {
          var _old$top2, _old$bottom2;
          return {
            top: [...((_old$top2 = old == null ? void 0 : old.top) != null ? _old$top2 : []).filter((d) => !(rowIds != null && rowIds.has(d))), ...Array.from(rowIds)],
            bottom: ((_old$bottom2 = old == null ? void 0 : old.bottom) != null ? _old$bottom2 : []).filter((d) => !(rowIds != null && rowIds.has(d)))
          };
        }
        return {
          top: ((_old$top3 = old == null ? void 0 : old.top) != null ? _old$top3 : []).filter((d) => !(rowIds != null && rowIds.has(d))),
          bottom: ((_old$bottom3 = old == null ? void 0 : old.bottom) != null ? _old$bottom3 : []).filter((d) => !(rowIds != null && rowIds.has(d)))
        };
      });
    };
    row.getCanPin = () => {
      var _ref3;
      const {
        enableRowPinning,
        enablePinning
      } = table.options;
      if (typeof enableRowPinning === "function") {
        return enableRowPinning(row);
      }
      return (_ref3 = enableRowPinning != null ? enableRowPinning : enablePinning) != null ? _ref3 : true;
    };
    row.getIsPinned = () => {
      const rowIds = [row.id];
      const {
        top,
        bottom
      } = table.getState().rowPinning;
      const isTop = rowIds.some((d) => top == null ? void 0 : top.includes(d));
      const isBottom = rowIds.some((d) => bottom == null ? void 0 : bottom.includes(d));
      return isTop ? "top" : isBottom ? "bottom" : false;
    };
    row.getPinnedIndex = () => {
      var _ref4, _visiblePinnedRowIds$;
      const position = row.getIsPinned();
      if (!position) return -1;
      const visiblePinnedRowIds = (_ref4 = position === "top" ? table.getTopRows() : table.getBottomRows()) == null ? void 0 : _ref4.map((_ref5) => {
        let {
          id
        } = _ref5;
        return id;
      });
      return (_visiblePinnedRowIds$ = visiblePinnedRowIds == null ? void 0 : visiblePinnedRowIds.indexOf(row.id)) != null ? _visiblePinnedRowIds$ : -1;
    };
  },
  createTable: (table) => {
    table.setRowPinning = (updater) => table.options.onRowPinningChange == null ? void 0 : table.options.onRowPinningChange(updater);
    table.resetRowPinning = (defaultState) => {
      var _table$initialState$r, _table$initialState;
      return table.setRowPinning(defaultState ? getDefaultRowPinningState() : (_table$initialState$r = (_table$initialState = table.initialState) == null ? void 0 : _table$initialState.rowPinning) != null ? _table$initialState$r : getDefaultRowPinningState());
    };
    table.getIsSomeRowsPinned = (position) => {
      var _pinningState$positio;
      const pinningState = table.getState().rowPinning;
      if (!position) {
        var _pinningState$top, _pinningState$bottom;
        return Boolean(((_pinningState$top = pinningState.top) == null ? void 0 : _pinningState$top.length) || ((_pinningState$bottom = pinningState.bottom) == null ? void 0 : _pinningState$bottom.length));
      }
      return Boolean((_pinningState$positio = pinningState[position]) == null ? void 0 : _pinningState$positio.length);
    };
    table._getPinnedRows = (visibleRows, pinnedRowIds, position) => {
      var _table$options$keepPi;
      const rows = ((_table$options$keepPi = table.options.keepPinnedRows) != null ? _table$options$keepPi : true) ? (
        //get all rows that are pinned even if they would not be otherwise visible
        //account for expanded parent rows, but not pagination or filtering
        (pinnedRowIds != null ? pinnedRowIds : []).map((rowId) => {
          const row = table.getRow(rowId, true);
          return row.getIsAllParentsExpanded() ? row : null;
        })
      ) : (
        //else get only visible rows that are pinned
        (pinnedRowIds != null ? pinnedRowIds : []).map((rowId) => visibleRows.find((row) => row.id === rowId))
      );
      return rows.filter(Boolean).map((d) => ({
        ...d,
        position
      }));
    };
    table.getTopRows = memo$1(() => [table.getRowModel().rows, table.getState().rowPinning.top], (allRows, topPinnedRowIds) => table._getPinnedRows(allRows, topPinnedRowIds, "top"), getMemoOptions(table.options, "debugRows"));
    table.getBottomRows = memo$1(() => [table.getRowModel().rows, table.getState().rowPinning.bottom], (allRows, bottomPinnedRowIds) => table._getPinnedRows(allRows, bottomPinnedRowIds, "bottom"), getMemoOptions(table.options, "debugRows"));
    table.getCenterRows = memo$1(() => [table.getRowModel().rows, table.getState().rowPinning.top, table.getState().rowPinning.bottom], (allRows, top, bottom) => {
      const topAndBottom = /* @__PURE__ */ new Set([...top != null ? top : [], ...bottom != null ? bottom : []]);
      return allRows.filter((d) => !topAndBottom.has(d.id));
    }, getMemoOptions(table.options, "debugRows"));
  }
};
const RowSelection = {
  getInitialState: (state) => {
    return {
      rowSelection: {},
      ...state
    };
  },
  getDefaultOptions: (table) => {
    return {
      onRowSelectionChange: makeStateUpdater("rowSelection", table),
      enableRowSelection: true,
      enableMultiRowSelection: true,
      enableSubRowSelection: true
      // enableGroupingRowSelection: false,
      // isAdditiveSelectEvent: (e: unknown) => !!e.metaKey,
      // isInclusiveSelectEvent: (e: unknown) => !!e.shiftKey,
    };
  },
  createTable: (table) => {
    table.setRowSelection = (updater) => table.options.onRowSelectionChange == null ? void 0 : table.options.onRowSelectionChange(updater);
    table.resetRowSelection = (defaultState) => {
      var _table$initialState$r;
      return table.setRowSelection(defaultState ? {} : (_table$initialState$r = table.initialState.rowSelection) != null ? _table$initialState$r : {});
    };
    table.toggleAllRowsSelected = (value) => {
      table.setRowSelection((old) => {
        value = typeof value !== "undefined" ? value : !table.getIsAllRowsSelected();
        const rowSelection = {
          ...old
        };
        const preGroupedFlatRows = table.getPreGroupedRowModel().flatRows;
        if (value) {
          preGroupedFlatRows.forEach((row) => {
            if (!row.getCanSelect()) {
              return;
            }
            rowSelection[row.id] = true;
          });
        } else {
          preGroupedFlatRows.forEach((row) => {
            delete rowSelection[row.id];
          });
        }
        return rowSelection;
      });
    };
    table.toggleAllPageRowsSelected = (value) => table.setRowSelection((old) => {
      const resolvedValue = typeof value !== "undefined" ? value : !table.getIsAllPageRowsSelected();
      const rowSelection = {
        ...old
      };
      table.getRowModel().rows.forEach((row) => {
        mutateRowIsSelected(rowSelection, row.id, resolvedValue, true, table);
      });
      return rowSelection;
    });
    table.getPreSelectedRowModel = () => table.getCoreRowModel();
    table.getSelectedRowModel = memo$1(() => [table.getState().rowSelection, table.getCoreRowModel()], (rowSelection, rowModel) => {
      if (!Object.keys(rowSelection).length) {
        return {
          rows: [],
          flatRows: [],
          rowsById: {}
        };
      }
      return selectRowsFn(table, rowModel);
    }, getMemoOptions(table.options, "debugTable"));
    table.getFilteredSelectedRowModel = memo$1(() => [table.getState().rowSelection, table.getFilteredRowModel()], (rowSelection, rowModel) => {
      if (!Object.keys(rowSelection).length) {
        return {
          rows: [],
          flatRows: [],
          rowsById: {}
        };
      }
      return selectRowsFn(table, rowModel);
    }, getMemoOptions(table.options, "debugTable"));
    table.getGroupedSelectedRowModel = memo$1(() => [table.getState().rowSelection, table.getSortedRowModel()], (rowSelection, rowModel) => {
      if (!Object.keys(rowSelection).length) {
        return {
          rows: [],
          flatRows: [],
          rowsById: {}
        };
      }
      return selectRowsFn(table, rowModel);
    }, getMemoOptions(table.options, "debugTable"));
    table.getIsAllRowsSelected = () => {
      const preGroupedFlatRows = table.getFilteredRowModel().flatRows;
      const {
        rowSelection
      } = table.getState();
      let isAllRowsSelected = Boolean(preGroupedFlatRows.length && Object.keys(rowSelection).length);
      if (isAllRowsSelected) {
        if (preGroupedFlatRows.some((row) => row.getCanSelect() && !rowSelection[row.id])) {
          isAllRowsSelected = false;
        }
      }
      return isAllRowsSelected;
    };
    table.getIsAllPageRowsSelected = () => {
      const paginationFlatRows = table.getPaginationRowModel().flatRows.filter((row) => row.getCanSelect());
      const {
        rowSelection
      } = table.getState();
      let isAllPageRowsSelected = !!paginationFlatRows.length;
      if (isAllPageRowsSelected && paginationFlatRows.some((row) => !rowSelection[row.id])) {
        isAllPageRowsSelected = false;
      }
      return isAllPageRowsSelected;
    };
    table.getIsSomeRowsSelected = () => {
      var _table$getState$rowSe;
      const totalSelected = Object.keys((_table$getState$rowSe = table.getState().rowSelection) != null ? _table$getState$rowSe : {}).length;
      return totalSelected > 0 && totalSelected < table.getFilteredRowModel().flatRows.length;
    };
    table.getIsSomePageRowsSelected = () => {
      const paginationFlatRows = table.getPaginationRowModel().flatRows;
      return table.getIsAllPageRowsSelected() ? false : paginationFlatRows.filter((row) => row.getCanSelect()).some((d) => d.getIsSelected() || d.getIsSomeSelected());
    };
    table.getToggleAllRowsSelectedHandler = () => {
      return (e) => {
        table.toggleAllRowsSelected(e.target.checked);
      };
    };
    table.getToggleAllPageRowsSelectedHandler = () => {
      return (e) => {
        table.toggleAllPageRowsSelected(e.target.checked);
      };
    };
  },
  createRow: (row, table) => {
    row.toggleSelected = (value, opts) => {
      const isSelected = row.getIsSelected();
      table.setRowSelection((old) => {
        var _opts$selectChildren;
        value = typeof value !== "undefined" ? value : !isSelected;
        if (row.getCanSelect() && isSelected === value) {
          return old;
        }
        const selectedRowIds = {
          ...old
        };
        mutateRowIsSelected(selectedRowIds, row.id, value, (_opts$selectChildren = opts == null ? void 0 : opts.selectChildren) != null ? _opts$selectChildren : true, table);
        return selectedRowIds;
      });
    };
    row.getIsSelected = () => {
      const {
        rowSelection
      } = table.getState();
      return isRowSelected(row, rowSelection);
    };
    row.getIsSomeSelected = () => {
      const {
        rowSelection
      } = table.getState();
      return isSubRowSelected(row, rowSelection) === "some";
    };
    row.getIsAllSubRowsSelected = () => {
      const {
        rowSelection
      } = table.getState();
      return isSubRowSelected(row, rowSelection) === "all";
    };
    row.getCanSelect = () => {
      var _table$options$enable;
      if (typeof table.options.enableRowSelection === "function") {
        return table.options.enableRowSelection(row);
      }
      return (_table$options$enable = table.options.enableRowSelection) != null ? _table$options$enable : true;
    };
    row.getCanSelectSubRows = () => {
      var _table$options$enable2;
      if (typeof table.options.enableSubRowSelection === "function") {
        return table.options.enableSubRowSelection(row);
      }
      return (_table$options$enable2 = table.options.enableSubRowSelection) != null ? _table$options$enable2 : true;
    };
    row.getCanMultiSelect = () => {
      var _table$options$enable3;
      if (typeof table.options.enableMultiRowSelection === "function") {
        return table.options.enableMultiRowSelection(row);
      }
      return (_table$options$enable3 = table.options.enableMultiRowSelection) != null ? _table$options$enable3 : true;
    };
    row.getToggleSelectedHandler = () => {
      const canSelect = row.getCanSelect();
      return (e) => {
        var _target;
        if (!canSelect) return;
        row.toggleSelected((_target = e.target) == null ? void 0 : _target.checked);
      };
    };
  }
};
const mutateRowIsSelected = (selectedRowIds, id, value, includeChildren, table) => {
  var _row$subRows;
  const row = table.getRow(id, true);
  if (value) {
    if (!row.getCanMultiSelect()) {
      Object.keys(selectedRowIds).forEach((key) => delete selectedRowIds[key]);
    }
    if (row.getCanSelect()) {
      selectedRowIds[id] = true;
    }
  } else {
    delete selectedRowIds[id];
  }
  if (includeChildren && (_row$subRows = row.subRows) != null && _row$subRows.length && row.getCanSelectSubRows()) {
    row.subRows.forEach((row2) => mutateRowIsSelected(selectedRowIds, row2.id, value, includeChildren, table));
  }
};
function selectRowsFn(table, rowModel) {
  const rowSelection = table.getState().rowSelection;
  const newSelectedFlatRows = [];
  const newSelectedRowsById = {};
  const recurseRows = function(rows, depth) {
    return rows.map((row) => {
      var _row$subRows2;
      const isSelected = isRowSelected(row, rowSelection);
      if (isSelected) {
        newSelectedFlatRows.push(row);
        newSelectedRowsById[row.id] = row;
      }
      if ((_row$subRows2 = row.subRows) != null && _row$subRows2.length) {
        row = {
          ...row,
          subRows: recurseRows(row.subRows)
        };
      }
      if (isSelected) {
        return row;
      }
    }).filter(Boolean);
  };
  return {
    rows: recurseRows(rowModel.rows),
    flatRows: newSelectedFlatRows,
    rowsById: newSelectedRowsById
  };
}
function isRowSelected(row, selection) {
  var _selection$row$id;
  return (_selection$row$id = selection[row.id]) != null ? _selection$row$id : false;
}
function isSubRowSelected(row, selection, table) {
  var _row$subRows3;
  if (!((_row$subRows3 = row.subRows) != null && _row$subRows3.length)) return false;
  let allChildrenSelected = true;
  let someSelected = false;
  row.subRows.forEach((subRow) => {
    if (someSelected && !allChildrenSelected) {
      return;
    }
    if (subRow.getCanSelect()) {
      if (isRowSelected(subRow, selection)) {
        someSelected = true;
      } else {
        allChildrenSelected = false;
      }
    }
    if (subRow.subRows && subRow.subRows.length) {
      const subRowChildrenSelected = isSubRowSelected(subRow, selection);
      if (subRowChildrenSelected === "all") {
        someSelected = true;
      } else if (subRowChildrenSelected === "some") {
        someSelected = true;
        allChildrenSelected = false;
      } else {
        allChildrenSelected = false;
      }
    }
  });
  return allChildrenSelected ? "all" : someSelected ? "some" : false;
}
const reSplitAlphaNumeric = /([0-9]+)/gm;
const alphanumeric = (rowA, rowB, columnId) => {
  return compareAlphanumeric(toString(rowA.getValue(columnId)).toLowerCase(), toString(rowB.getValue(columnId)).toLowerCase());
};
const alphanumericCaseSensitive = (rowA, rowB, columnId) => {
  return compareAlphanumeric(toString(rowA.getValue(columnId)), toString(rowB.getValue(columnId)));
};
const text = (rowA, rowB, columnId) => {
  return compareBasic(toString(rowA.getValue(columnId)).toLowerCase(), toString(rowB.getValue(columnId)).toLowerCase());
};
const textCaseSensitive = (rowA, rowB, columnId) => {
  return compareBasic(toString(rowA.getValue(columnId)), toString(rowB.getValue(columnId)));
};
const datetime = (rowA, rowB, columnId) => {
  const a = rowA.getValue(columnId);
  const b = rowB.getValue(columnId);
  return a > b ? 1 : a < b ? -1 : 0;
};
const basic = (rowA, rowB, columnId) => {
  return compareBasic(rowA.getValue(columnId), rowB.getValue(columnId));
};
function compareBasic(a, b) {
  return a === b ? 0 : a > b ? 1 : -1;
}
function toString(a) {
  if (typeof a === "number") {
    if (isNaN(a) || a === Infinity || a === -Infinity) {
      return "";
    }
    return String(a);
  }
  if (typeof a === "string") {
    return a;
  }
  return "";
}
function compareAlphanumeric(aStr, bStr) {
  const a = aStr.split(reSplitAlphaNumeric).filter(Boolean);
  const b = bStr.split(reSplitAlphaNumeric).filter(Boolean);
  while (a.length && b.length) {
    const aa = a.shift();
    const bb = b.shift();
    const an = parseInt(aa, 10);
    const bn = parseInt(bb, 10);
    const combo = [an, bn].sort();
    if (isNaN(combo[0])) {
      if (aa > bb) {
        return 1;
      }
      if (bb > aa) {
        return -1;
      }
      continue;
    }
    if (isNaN(combo[1])) {
      return isNaN(an) ? -1 : 1;
    }
    if (an > bn) {
      return 1;
    }
    if (bn > an) {
      return -1;
    }
  }
  return a.length - b.length;
}
const sortingFns = {
  alphanumeric,
  alphanumericCaseSensitive,
  text,
  textCaseSensitive,
  datetime,
  basic
};
const RowSorting = {
  getInitialState: (state) => {
    return {
      sorting: [],
      ...state
    };
  },
  getDefaultColumnDef: () => {
    return {
      sortingFn: "auto",
      sortUndefined: 1
    };
  },
  getDefaultOptions: (table) => {
    return {
      onSortingChange: makeStateUpdater("sorting", table),
      isMultiSortEvent: (e) => {
        return e.shiftKey;
      }
    };
  },
  createColumn: (column, table) => {
    column.getAutoSortingFn = () => {
      const firstRows = table.getFilteredRowModel().flatRows.slice(10);
      let isString = false;
      for (const row of firstRows) {
        const value = row == null ? void 0 : row.getValue(column.id);
        if (Object.prototype.toString.call(value) === "[object Date]") {
          return sortingFns.datetime;
        }
        if (typeof value === "string") {
          isString = true;
          if (value.split(reSplitAlphaNumeric).length > 1) {
            return sortingFns.alphanumeric;
          }
        }
      }
      if (isString) {
        return sortingFns.text;
      }
      return sortingFns.basic;
    };
    column.getAutoSortDir = () => {
      const firstRow = table.getFilteredRowModel().flatRows[0];
      const value = firstRow == null ? void 0 : firstRow.getValue(column.id);
      if (typeof value === "string") {
        return "asc";
      }
      return "desc";
    };
    column.getSortingFn = () => {
      var _table$options$sortin, _table$options$sortin2;
      if (!column) {
        throw new Error();
      }
      return isFunction(column.columnDef.sortingFn) ? column.columnDef.sortingFn : column.columnDef.sortingFn === "auto" ? column.getAutoSortingFn() : (_table$options$sortin = (_table$options$sortin2 = table.options.sortingFns) == null ? void 0 : _table$options$sortin2[column.columnDef.sortingFn]) != null ? _table$options$sortin : sortingFns[column.columnDef.sortingFn];
    };
    column.toggleSorting = (desc, multi) => {
      const nextSortingOrder = column.getNextSortingOrder();
      const hasManualValue = typeof desc !== "undefined" && desc !== null;
      table.setSorting((old) => {
        const existingSorting = old == null ? void 0 : old.find((d) => d.id === column.id);
        const existingIndex = old == null ? void 0 : old.findIndex((d) => d.id === column.id);
        let newSorting = [];
        let sortAction;
        let nextDesc = hasManualValue ? desc : nextSortingOrder === "desc";
        if (old != null && old.length && column.getCanMultiSort() && multi) {
          if (existingSorting) {
            sortAction = "toggle";
          } else {
            sortAction = "add";
          }
        } else {
          if (old != null && old.length && existingIndex !== old.length - 1) {
            sortAction = "replace";
          } else if (existingSorting) {
            sortAction = "toggle";
          } else {
            sortAction = "replace";
          }
        }
        if (sortAction === "toggle") {
          if (!hasManualValue) {
            if (!nextSortingOrder) {
              sortAction = "remove";
            }
          }
        }
        if (sortAction === "add") {
          var _table$options$maxMul;
          newSorting = [...old, {
            id: column.id,
            desc: nextDesc
          }];
          newSorting.splice(0, newSorting.length - ((_table$options$maxMul = table.options.maxMultiSortColCount) != null ? _table$options$maxMul : Number.MAX_SAFE_INTEGER));
        } else if (sortAction === "toggle") {
          newSorting = old.map((d) => {
            if (d.id === column.id) {
              return {
                ...d,
                desc: nextDesc
              };
            }
            return d;
          });
        } else if (sortAction === "remove") {
          newSorting = old.filter((d) => d.id !== column.id);
        } else {
          newSorting = [{
            id: column.id,
            desc: nextDesc
          }];
        }
        return newSorting;
      });
    };
    column.getFirstSortDir = () => {
      var _ref, _column$columnDef$sor;
      const sortDescFirst = (_ref = (_column$columnDef$sor = column.columnDef.sortDescFirst) != null ? _column$columnDef$sor : table.options.sortDescFirst) != null ? _ref : column.getAutoSortDir() === "desc";
      return sortDescFirst ? "desc" : "asc";
    };
    column.getNextSortingOrder = (multi) => {
      var _table$options$enable, _table$options$enable2;
      const firstSortDirection = column.getFirstSortDir();
      const isSorted = column.getIsSorted();
      if (!isSorted) {
        return firstSortDirection;
      }
      if (isSorted !== firstSortDirection && ((_table$options$enable = table.options.enableSortingRemoval) != null ? _table$options$enable : true) && // If enableSortRemove, enable in general
      (multi ? (_table$options$enable2 = table.options.enableMultiRemove) != null ? _table$options$enable2 : true : true)) {
        return false;
      }
      return isSorted === "desc" ? "asc" : "desc";
    };
    column.getCanSort = () => {
      var _column$columnDef$ena, _table$options$enable3;
      return ((_column$columnDef$ena = column.columnDef.enableSorting) != null ? _column$columnDef$ena : true) && ((_table$options$enable3 = table.options.enableSorting) != null ? _table$options$enable3 : true) && !!column.accessorFn;
    };
    column.getCanMultiSort = () => {
      var _ref2, _column$columnDef$ena2;
      return (_ref2 = (_column$columnDef$ena2 = column.columnDef.enableMultiSort) != null ? _column$columnDef$ena2 : table.options.enableMultiSort) != null ? _ref2 : !!column.accessorFn;
    };
    column.getIsSorted = () => {
      var _table$getState$sorti;
      const columnSort = (_table$getState$sorti = table.getState().sorting) == null ? void 0 : _table$getState$sorti.find((d) => d.id === column.id);
      return !columnSort ? false : columnSort.desc ? "desc" : "asc";
    };
    column.getSortIndex = () => {
      var _table$getState$sorti2, _table$getState$sorti3;
      return (_table$getState$sorti2 = (_table$getState$sorti3 = table.getState().sorting) == null ? void 0 : _table$getState$sorti3.findIndex((d) => d.id === column.id)) != null ? _table$getState$sorti2 : -1;
    };
    column.clearSorting = () => {
      table.setSorting((old) => old != null && old.length ? old.filter((d) => d.id !== column.id) : []);
    };
    column.getToggleSortingHandler = () => {
      const canSort = column.getCanSort();
      return (e) => {
        if (!canSort) return;
        e.persist == null || e.persist();
        column.toggleSorting == null || column.toggleSorting(void 0, column.getCanMultiSort() ? table.options.isMultiSortEvent == null ? void 0 : table.options.isMultiSortEvent(e) : false);
      };
    };
  },
  createTable: (table) => {
    table.setSorting = (updater) => table.options.onSortingChange == null ? void 0 : table.options.onSortingChange(updater);
    table.resetSorting = (defaultState) => {
      var _table$initialState$s, _table$initialState;
      table.setSorting(defaultState ? [] : (_table$initialState$s = (_table$initialState = table.initialState) == null ? void 0 : _table$initialState.sorting) != null ? _table$initialState$s : []);
    };
    table.getPreSortedRowModel = () => table.getGroupedRowModel();
    table.getSortedRowModel = () => {
      if (!table._getSortedRowModel && table.options.getSortedRowModel) {
        table._getSortedRowModel = table.options.getSortedRowModel(table);
      }
      if (table.options.manualSorting || !table._getSortedRowModel) {
        return table.getPreSortedRowModel();
      }
      return table._getSortedRowModel();
    };
  }
};
const builtInFeatures = [
  Headers$1,
  ColumnVisibility,
  ColumnOrdering,
  ColumnPinning,
  ColumnFaceting,
  ColumnFiltering,
  GlobalFaceting,
  //depends on ColumnFaceting
  GlobalFiltering,
  //depends on ColumnFiltering
  RowSorting,
  ColumnGrouping,
  //depends on RowSorting
  RowExpanding,
  RowPagination,
  RowPinning,
  RowSelection,
  ColumnSizing
];
function createTable(options) {
  var _options$_features, _options$initialState;
  const _features = [...builtInFeatures, ...(_options$_features = options._features) != null ? _options$_features : []];
  let table = {
    _features
  };
  const defaultOptions2 = table._features.reduce((obj, feature) => {
    return Object.assign(obj, feature.getDefaultOptions == null ? void 0 : feature.getDefaultOptions(table));
  }, {});
  const mergeOptions = (options2) => {
    if (table.options.mergeOptions) {
      return table.options.mergeOptions(defaultOptions2, options2);
    }
    return {
      ...defaultOptions2,
      ...options2
    };
  };
  const coreInitialState = {};
  let initialState = {
    ...coreInitialState,
    ...(_options$initialState = options.initialState) != null ? _options$initialState : {}
  };
  table._features.forEach((feature) => {
    var _feature$getInitialSt;
    initialState = (_feature$getInitialSt = feature.getInitialState == null ? void 0 : feature.getInitialState(initialState)) != null ? _feature$getInitialSt : initialState;
  });
  const queued = [];
  let queuedTimeout = false;
  const coreInstance = {
    _features,
    options: {
      ...defaultOptions2,
      ...options
    },
    initialState,
    _queue: (cb) => {
      queued.push(cb);
      if (!queuedTimeout) {
        queuedTimeout = true;
        Promise.resolve().then(() => {
          while (queued.length) {
            queued.shift()();
          }
          queuedTimeout = false;
        }).catch((error) => setTimeout(() => {
          throw error;
        }));
      }
    },
    reset: () => {
      table.setState(table.initialState);
    },
    setOptions: (updater) => {
      const newOptions = functionalUpdate(updater, table.options);
      table.options = mergeOptions(newOptions);
    },
    getState: () => {
      return table.options.state;
    },
    setState: (updater) => {
      table.options.onStateChange == null || table.options.onStateChange(updater);
    },
    _getRowId: (row, index, parent) => {
      var _table$options$getRow;
      return (_table$options$getRow = table.options.getRowId == null ? void 0 : table.options.getRowId(row, index, parent)) != null ? _table$options$getRow : `${parent ? [parent.id, index].join(".") : index}`;
    },
    getCoreRowModel: () => {
      if (!table._getCoreRowModel) {
        table._getCoreRowModel = table.options.getCoreRowModel(table);
      }
      return table._getCoreRowModel();
    },
    // The final calls start at the bottom of the model,
    // expanded rows, which then work their way up
    getRowModel: () => {
      return table.getPaginationRowModel();
    },
    //in next version, we should just pass in the row model as the optional 2nd arg
    getRow: (id, searchAll) => {
      let row = (searchAll ? table.getPrePaginationRowModel() : table.getRowModel()).rowsById[id];
      if (!row) {
        row = table.getCoreRowModel().rowsById[id];
        if (!row) {
          throw new Error();
        }
      }
      return row;
    },
    _getDefaultColumnDef: memo$1(() => [table.options.defaultColumn], (defaultColumn) => {
      var _defaultColumn;
      defaultColumn = (_defaultColumn = defaultColumn) != null ? _defaultColumn : {};
      return {
        header: (props) => {
          const resolvedColumnDef = props.header.column.columnDef;
          if (resolvedColumnDef.accessorKey) {
            return resolvedColumnDef.accessorKey;
          }
          if (resolvedColumnDef.accessorFn) {
            return resolvedColumnDef.id;
          }
          return null;
        },
        // footer: props => props.header.column.id,
        cell: (props) => {
          var _props$renderValue$to, _props$renderValue;
          return (_props$renderValue$to = (_props$renderValue = props.renderValue()) == null || _props$renderValue.toString == null ? void 0 : _props$renderValue.toString()) != null ? _props$renderValue$to : null;
        },
        ...table._features.reduce((obj, feature) => {
          return Object.assign(obj, feature.getDefaultColumnDef == null ? void 0 : feature.getDefaultColumnDef());
        }, {}),
        ...defaultColumn
      };
    }, getMemoOptions(options, "debugColumns")),
    _getColumnDefs: () => table.options.columns,
    getAllColumns: memo$1(() => [table._getColumnDefs()], (columnDefs) => {
      const recurseColumns = function(columnDefs2, parent, depth) {
        if (depth === void 0) {
          depth = 0;
        }
        return columnDefs2.map((columnDef) => {
          const column = createColumn(table, columnDef, depth, parent);
          const groupingColumnDef = columnDef;
          column.columns = groupingColumnDef.columns ? recurseColumns(groupingColumnDef.columns, column, depth + 1) : [];
          return column;
        });
      };
      return recurseColumns(columnDefs);
    }, getMemoOptions(options, "debugColumns")),
    getAllFlatColumns: memo$1(() => [table.getAllColumns()], (allColumns) => {
      return allColumns.flatMap((column) => {
        return column.getFlatColumns();
      });
    }, getMemoOptions(options, "debugColumns")),
    _getAllFlatColumnsById: memo$1(() => [table.getAllFlatColumns()], (flatColumns) => {
      return flatColumns.reduce((acc, column) => {
        acc[column.id] = column;
        return acc;
      }, {});
    }, getMemoOptions(options, "debugColumns")),
    getAllLeafColumns: memo$1(() => [table.getAllColumns(), table._getOrderColumnsFn()], (allColumns, orderColumns2) => {
      let leafColumns = allColumns.flatMap((column) => column.getLeafColumns());
      return orderColumns2(leafColumns);
    }, getMemoOptions(options, "debugColumns")),
    getColumn: (columnId) => {
      const column = table._getAllFlatColumnsById()[columnId];
      return column;
    }
  };
  Object.assign(table, coreInstance);
  for (let index = 0; index < table._features.length; index++) {
    const feature = table._features[index];
    feature == null || feature.createTable == null || feature.createTable(table);
  }
  return table;
}
function getCoreRowModel() {
  return (table) => memo$1(() => [table.options.data], (data) => {
    const rowModel = {
      rows: [],
      flatRows: [],
      rowsById: {}
    };
    const accessRows = function(originalRows, depth, parentRow) {
      if (depth === void 0) {
        depth = 0;
      }
      const rows = [];
      for (let i = 0; i < originalRows.length; i++) {
        const row = createRow(table, table._getRowId(originalRows[i], i, parentRow), originalRows[i], i, depth, void 0, parentRow == null ? void 0 : parentRow.id);
        rowModel.flatRows.push(row);
        rowModel.rowsById[row.id] = row;
        rows.push(row);
        if (table.options.getSubRows) {
          var _row$originalSubRows;
          row.originalSubRows = table.options.getSubRows(originalRows[i], i);
          if ((_row$originalSubRows = row.originalSubRows) != null && _row$originalSubRows.length) {
            row.subRows = accessRows(row.originalSubRows, depth + 1, row);
          }
        }
      }
      return rows;
    };
    rowModel.rows = accessRows(data);
    return rowModel;
  }, getMemoOptions(table.options, "debugTable", "getRowModel", () => table._autoResetPageIndex()));
}
function filterRows(rows, filterRowImpl, table) {
  if (table.options.filterFromLeafRows) {
    return filterRowModelFromLeafs(rows, filterRowImpl, table);
  }
  return filterRowModelFromRoot(rows, filterRowImpl, table);
}
function filterRowModelFromLeafs(rowsToFilter, filterRow, table) {
  var _table$options$maxLea;
  const newFilteredFlatRows = [];
  const newFilteredRowsById = {};
  const maxDepth = (_table$options$maxLea = table.options.maxLeafRowFilterDepth) != null ? _table$options$maxLea : 100;
  const recurseFilterRows = function(rowsToFilter2, depth) {
    if (depth === void 0) {
      depth = 0;
    }
    const rows = [];
    for (let i = 0; i < rowsToFilter2.length; i++) {
      var _row$subRows;
      let row = rowsToFilter2[i];
      const newRow = createRow(table, row.id, row.original, row.index, row.depth, void 0, row.parentId);
      newRow.columnFilters = row.columnFilters;
      if ((_row$subRows = row.subRows) != null && _row$subRows.length && depth < maxDepth) {
        newRow.subRows = recurseFilterRows(row.subRows, depth + 1);
        row = newRow;
        if (filterRow(row) && !newRow.subRows.length) {
          rows.push(row);
          newFilteredRowsById[row.id] = row;
          newFilteredFlatRows.push(row);
          continue;
        }
        if (filterRow(row) || newRow.subRows.length) {
          rows.push(row);
          newFilteredRowsById[row.id] = row;
          newFilteredFlatRows.push(row);
          continue;
        }
      } else {
        row = newRow;
        if (filterRow(row)) {
          rows.push(row);
          newFilteredRowsById[row.id] = row;
          newFilteredFlatRows.push(row);
        }
      }
    }
    return rows;
  };
  return {
    rows: recurseFilterRows(rowsToFilter),
    flatRows: newFilteredFlatRows,
    rowsById: newFilteredRowsById
  };
}
function filterRowModelFromRoot(rowsToFilter, filterRow, table) {
  var _table$options$maxLea2;
  const newFilteredFlatRows = [];
  const newFilteredRowsById = {};
  const maxDepth = (_table$options$maxLea2 = table.options.maxLeafRowFilterDepth) != null ? _table$options$maxLea2 : 100;
  const recurseFilterRows = function(rowsToFilter2, depth) {
    if (depth === void 0) {
      depth = 0;
    }
    const rows = [];
    for (let i = 0; i < rowsToFilter2.length; i++) {
      let row = rowsToFilter2[i];
      const pass = filterRow(row);
      if (pass) {
        var _row$subRows2;
        if ((_row$subRows2 = row.subRows) != null && _row$subRows2.length && depth < maxDepth) {
          const newRow = createRow(table, row.id, row.original, row.index, row.depth, void 0, row.parentId);
          newRow.subRows = recurseFilterRows(row.subRows, depth + 1);
          row = newRow;
        }
        rows.push(row);
        newFilteredFlatRows.push(row);
        newFilteredRowsById[row.id] = row;
      }
    }
    return rows;
  };
  return {
    rows: recurseFilterRows(rowsToFilter),
    flatRows: newFilteredFlatRows,
    rowsById: newFilteredRowsById
  };
}
function getFilteredRowModel() {
  return (table) => memo$1(() => [table.getPreFilteredRowModel(), table.getState().columnFilters, table.getState().globalFilter], (rowModel, columnFilters, globalFilter) => {
    if (!rowModel.rows.length || !(columnFilters != null && columnFilters.length) && !globalFilter) {
      for (let i = 0; i < rowModel.flatRows.length; i++) {
        rowModel.flatRows[i].columnFilters = {};
        rowModel.flatRows[i].columnFiltersMeta = {};
      }
      return rowModel;
    }
    const resolvedColumnFilters = [];
    const resolvedGlobalFilters = [];
    (columnFilters != null ? columnFilters : []).forEach((d) => {
      var _filterFn$resolveFilt;
      const column = table.getColumn(d.id);
      if (!column) {
        return;
      }
      const filterFn = column.getFilterFn();
      if (!filterFn) {
        return;
      }
      resolvedColumnFilters.push({
        id: d.id,
        filterFn,
        resolvedValue: (_filterFn$resolveFilt = filterFn.resolveFilterValue == null ? void 0 : filterFn.resolveFilterValue(d.value)) != null ? _filterFn$resolveFilt : d.value
      });
    });
    const filterableIds = (columnFilters != null ? columnFilters : []).map((d) => d.id);
    const globalFilterFn = table.getGlobalFilterFn();
    const globallyFilterableColumns = table.getAllLeafColumns().filter((column) => column.getCanGlobalFilter());
    if (globalFilter && globalFilterFn && globallyFilterableColumns.length) {
      filterableIds.push("__global__");
      globallyFilterableColumns.forEach((column) => {
        var _globalFilterFn$resol;
        resolvedGlobalFilters.push({
          id: column.id,
          filterFn: globalFilterFn,
          resolvedValue: (_globalFilterFn$resol = globalFilterFn.resolveFilterValue == null ? void 0 : globalFilterFn.resolveFilterValue(globalFilter)) != null ? _globalFilterFn$resol : globalFilter
        });
      });
    }
    let currentColumnFilter;
    let currentGlobalFilter;
    for (let j = 0; j < rowModel.flatRows.length; j++) {
      const row = rowModel.flatRows[j];
      row.columnFilters = {};
      if (resolvedColumnFilters.length) {
        for (let i = 0; i < resolvedColumnFilters.length; i++) {
          currentColumnFilter = resolvedColumnFilters[i];
          const id = currentColumnFilter.id;
          row.columnFilters[id] = currentColumnFilter.filterFn(row, id, currentColumnFilter.resolvedValue, (filterMeta) => {
            row.columnFiltersMeta[id] = filterMeta;
          });
        }
      }
      if (resolvedGlobalFilters.length) {
        for (let i = 0; i < resolvedGlobalFilters.length; i++) {
          currentGlobalFilter = resolvedGlobalFilters[i];
          const id = currentGlobalFilter.id;
          if (currentGlobalFilter.filterFn(row, id, currentGlobalFilter.resolvedValue, (filterMeta) => {
            row.columnFiltersMeta[id] = filterMeta;
          })) {
            row.columnFilters.__global__ = true;
            break;
          }
        }
        if (row.columnFilters.__global__ !== true) {
          row.columnFilters.__global__ = false;
        }
      }
    }
    const filterRowsImpl = (row) => {
      for (let i = 0; i < filterableIds.length; i++) {
        if (row.columnFilters[filterableIds[i]] === false) {
          return false;
        }
      }
      return true;
    };
    return filterRows(rowModel.rows, filterRowsImpl, table);
  }, getMemoOptions(table.options, "debugTable", "getFilteredRowModel", () => table._autoResetPageIndex()));
}
function getSortedRowModel() {
  return (table) => memo$1(() => [table.getState().sorting, table.getPreSortedRowModel()], (sorting, rowModel) => {
    if (!rowModel.rows.length || !(sorting != null && sorting.length)) {
      return rowModel;
    }
    const sortingState = table.getState().sorting;
    const sortedFlatRows = [];
    const availableSorting = sortingState.filter((sort) => {
      var _table$getColumn;
      return (_table$getColumn = table.getColumn(sort.id)) == null ? void 0 : _table$getColumn.getCanSort();
    });
    const columnInfoById = {};
    availableSorting.forEach((sortEntry) => {
      const column = table.getColumn(sortEntry.id);
      if (!column) return;
      columnInfoById[sortEntry.id] = {
        sortUndefined: column.columnDef.sortUndefined,
        invertSorting: column.columnDef.invertSorting,
        sortingFn: column.getSortingFn()
      };
    });
    const sortData = (rows) => {
      const sortedData = rows.map((row) => ({
        ...row
      }));
      sortedData.sort((rowA, rowB) => {
        for (let i = 0; i < availableSorting.length; i += 1) {
          var _sortEntry$desc;
          const sortEntry = availableSorting[i];
          const columnInfo = columnInfoById[sortEntry.id];
          const sortUndefined = columnInfo.sortUndefined;
          const isDesc = (_sortEntry$desc = sortEntry == null ? void 0 : sortEntry.desc) != null ? _sortEntry$desc : false;
          let sortInt = 0;
          if (sortUndefined) {
            const aValue = rowA.getValue(sortEntry.id);
            const bValue = rowB.getValue(sortEntry.id);
            const aUndefined = aValue === void 0;
            const bUndefined = bValue === void 0;
            if (aUndefined || bUndefined) {
              if (sortUndefined === "first") return aUndefined ? -1 : 1;
              if (sortUndefined === "last") return aUndefined ? 1 : -1;
              sortInt = aUndefined && bUndefined ? 0 : aUndefined ? sortUndefined : -sortUndefined;
            }
          }
          if (sortInt === 0) {
            sortInt = columnInfo.sortingFn(rowA, rowB, sortEntry.id);
          }
          if (sortInt !== 0) {
            if (isDesc) {
              sortInt *= -1;
            }
            if (columnInfo.invertSorting) {
              sortInt *= -1;
            }
            return sortInt;
          }
        }
        return rowA.index - rowB.index;
      });
      sortedData.forEach((row) => {
        var _row$subRows;
        sortedFlatRows.push(row);
        if ((_row$subRows = row.subRows) != null && _row$subRows.length) {
          row.subRows = sortData(row.subRows);
        }
      });
      return sortedData;
    };
    return {
      rows: sortData(rowModel.rows),
      flatRows: sortedFlatRows,
      rowsById: rowModel.rowsById
    };
  }, getMemoOptions(table.options, "debugTable", "getSortedRowModel", () => table._autoResetPageIndex()));
}
/**
   * react-table
   *
   * Copyright (c) TanStack
   *
   * This source code is licensed under the MIT license found in the
   * LICENSE.md file in the root directory of this source tree.
   *
   * @license MIT
   */
function flexRender(Comp, props) {
  return !Comp ? null : isReactComponent(Comp) ? /* @__PURE__ */ React.createElement(Comp, props) : Comp;
}
function isReactComponent(component) {
  return isClassComponent(component) || typeof component === "function" || isExoticComponent(component);
}
function isClassComponent(component) {
  return typeof component === "function" && (() => {
    const proto = Object.getPrototypeOf(component);
    return proto.prototype && proto.prototype.isReactComponent;
  })();
}
function isExoticComponent(component) {
  return typeof component === "object" && typeof component.$$typeof === "symbol" && ["react.memo", "react.forward_ref"].includes(component.$$typeof.description);
}
function useReactTable(options) {
  const resolvedOptions = {
    state: {},
    // Dummy state
    onStateChange: () => {
    },
    // noop
    renderFallbackValue: null,
    ...options
  };
  const [tableRef] = React.useState(() => ({
    current: createTable(resolvedOptions)
  }));
  const [state, setState] = React.useState(() => tableRef.current.initialState);
  tableRef.current.setOptions((prev) => ({
    ...prev,
    ...options,
    state: {
      ...state,
      ...options.state
    },
    // Similarly, we'll maintain both our internal state and any user-provided
    // state.
    onStateChange: (updater) => {
      setState(updater);
      options.onStateChange == null || options.onStateChange(updater);
    }
  }));
  return tableRef.current;
}
function getMeasurementKey(item) {
  return typeof item === "object" ? item.key : item;
}
function createLazyMeasurementsView(cache, flat, built) {
  const count2 = cache.length;
  return new Proxy(cache, {
    get(target, prop, receiver) {
      if (typeof prop === "string") {
        const c = prop.charCodeAt(0);
        if (c >= 48 && c <= 57) {
          const i = +prop;
          if (Number.isInteger(i) && i >= 0 && i < count2) {
            let v = target[i];
            if (typeof v !== "object") {
              const s = flat[i * 2];
              v = target[i] = {
                index: i,
                key: v,
                start: s,
                size: flat[i * 2 + 1],
                end: s + flat[i * 2 + 1],
                lane: 0
              };
              built.push(i);
            }
            return v;
          }
        }
        if (prop === "length") return count2;
      }
      return Reflect.get(target, prop, receiver);
    }
  });
}
function memo(getDeps, fn, opts) {
  let deps = opts.initialDeps ?? [];
  let result;
  let isInitial = true;
  function memoizedFunction() {
    const newDeps = getDeps();
    const depsChanged = newDeps.length !== deps.length || newDeps.some((dep, index) => deps[index] !== dep);
    if (!depsChanged) {
      return result;
    }
    deps = newDeps;
    result = fn(...newDeps);
    if ((opts == null ? void 0 : opts.onChange) && !(isInitial && opts.skipInitialOnChange)) {
      opts.onChange(result);
    }
    isInitial = false;
    return result;
  }
  memoizedFunction.updateDeps = (newDeps) => {
    deps = newDeps;
  };
  return memoizedFunction;
}
function notUndefined(value, msg) {
  if (value === void 0) {
    throw new Error(`Unexpected undefined${""}`);
  } else {
    return value;
  }
}
const approxEqual = (a, b) => Math.abs(a - b) < 1.01;
const debounce = (targetWindow, fn, ms) => {
  let timeoutId;
  return Object.assign(
    function(...args) {
      targetWindow.clearTimeout(timeoutId);
      timeoutId = targetWindow.setTimeout(() => fn.apply(this, args), ms);
    },
    {
      // The handle is closure-local, so a caller that has already
      // unsubscribed has no way to stop a queued call. Teardown paths use
      // this to drop the pending invocation instead of letting it land.
      cancel: () => {
        targetWindow.clearTimeout(timeoutId);
      }
    }
  );
};
function classifyScrollEvent({
  offset,
  isScrolling,
  elementMax,
  holdOffset,
  scrollOffset,
  pendingWrite,
  clampedMaxAtWrite,
  ownWriteAt
}) {
  var _a;
  if (isScrolling && pendingWrite === null && offset === scrollOffset) {
    return "spurious";
  }
  if (pendingWrite !== null && Math.abs(offset - pendingWrite.target) < 1.5) {
    return "readBack";
  }
  if (pendingWrite !== null && !pendingWrite.smooth && elementMax !== null && pendingWrite.target > elementMax + holdOffset + 0.5 && Math.abs(offset - (elementMax + holdOffset)) < 1.5) {
    return "clampedReadBack";
  }
  if (pendingWrite !== null && !pendingWrite.smooth && ((_a = pendingWrite.lowMaxes) == null ? void 0 : _a.some((max2) => Math.abs(offset - max2) < 1.5))) {
    return "clampedReadBack";
  }
  if (clampedMaxAtWrite !== null && Math.abs(offset - clampedMaxAtWrite) < 1.5) {
    return "clampedEcho";
  }
  if (!isScrolling && ownWriteAt !== null && Math.abs(offset - ownWriteAt) < 1.5) {
    return "restEcho";
  }
  return "external";
}
const isAnimating = (phase) => phase === "smooth" || phase === "smoothFinishing";
function externalRetiresCommand({
  kind,
  offset,
  command,
  target,
  prevOffset,
  maxOffset
}) {
  let fresh;
  const freshTarget = () => fresh ?? (fresh = target());
  return kind !== "spurious" && kind !== "readBack" && // Our own write, clamped (`clampedReadBack`, #1310): the command is not
  // retired by it, and reconcile retargets below the new max.
  kind !== "clampedReadBack" && (command == null ? void 0 : command.index) != null && // Nothing has been written for a command waiting for the tail; these
  // are the fling's events.
  command.phase !== "queued" && // A non-smooth write lands at once, so any other scroll event is the
  // user's, even before reconcile saw the target reached (the target may
  // keep moving, or iOS ignored the write under a finger). A write the
  // browser clamped because the sizer hasn't grown yet reads back at the
  // max, which is also where the fresh target clamps, so the check below
  // keeps it reconciling (#1294). While a smooth scroll's animation may
  // still report, its events look like a user's, so it yields only once it
  // has landed.
  !isAnimating(command.phase) && !approxEqual(offset, command.lastTargetOffset) && !approxEqual(offset, freshTarget()) && // The max dropped below where the element was (our last write, or a
  // compensation write since) and the browser clamped it there. The fresh
  // target moved too (an `auto` target that now fits switches edges), so
  // reconcile writes it.
  !(prevOffset > offset && !approxEqual(prevOffset, offset) && approxEqual(offset, maxOffset())) && // Our own write reported again at rest (`restEcho`): nothing else has
  // moved the element. Once the target has moved since the command wrote
  // it, reconcile lands the command there (with `scrollend`, a correction's
  // echo arrives before reconcile has run on the measurements behind it).
  // While it has not, reconcile brings the element back only on a frame
  // before this echo; with `scrollend` there is none, and the command ends
  // here.
  (kind !== "restEcho" || freshTarget() === command.lastTargetOffset) && // A compensation write's clamped echo (#1258) keeps the command. The
  // order is deliberate, not tidiness: this clause stays after `target()`
  // (and `clampedReadBack` before it) because `target()` can rebuild the
  // measurements, so it must run for exactly the events it always did.
  kind !== "clampedEcho";
}
const FLING_WINDOW_MS = 40;
function flingSpedUp(samples) {
  const last = samples[samples.length - 1];
  if (last === void 0) return false;
  let j = samples.length - 2;
  while (j >= 0 && last.t - samples[j].t < FLING_WINDOW_MS) j--;
  if (j < 0) return false;
  const mid = samples[j];
  let k = j - 1;
  while (k >= 0 && mid.t - samples[k].t < FLING_WINDOW_MS) k--;
  if (k < 0) return false;
  const first = samples[k];
  const recent = (last.offset - mid.offset) / (last.t - mid.t);
  const before = (mid.offset - first.offset) / (mid.t - first.t);
  return recent * before >= 0 && Math.abs(recent) >= 2 * Math.abs(before) && Math.abs(recent) - Math.abs(before) >= 0.8;
}
function flingCaught(samples) {
  const last = samples[samples.length - 1];
  if (last === void 0) return false;
  let j = samples.length - 2;
  while (j >= 0 && last.t - samples[j].t < FLING_WINDOW_MS) j--;
  if (j < 0) return false;
  const from = samples[j];
  return Math.abs(last.offset - from.offset) / (last.t - from.t) >= 0.05;
}
let _isIOSResult;
const isIOSWebKit = () => {
  if (_isIOSResult !== void 0) return _isIOSResult;
  if (typeof navigator === "undefined") return _isIOSResult = false;
  if (/iP(hone|od|ad)/.test(navigator.userAgent)) return _isIOSResult = true;
  const mtp = navigator.maxTouchPoints;
  return _isIOSResult = navigator.platform === "MacIntel" && mtp !== void 0 && mtp > 0;
};
let _iosMomentumOverridesWritesResult;
const iosMomentumOverridesWrites = () => {
  if (_iosMomentumOverridesWritesResult !== void 0) {
    return _iosMomentumOverridesWritesResult;
  }
  return _iosMomentumOverridesWritesResult = isIOSWebKit() && typeof CSS !== "undefined" && typeof CSS.supports === "function" && CSS.supports("overflow-anchor: auto");
};
const momentumOverridesWrites = () => !isIOSWebKit() || iosMomentumOverridesWrites();
let _isWebKitResult;
const isWebKit = () => {
  if (_isWebKitResult !== void 0) return _isWebKitResult;
  if (typeof navigator === "undefined") return _isWebKitResult = false;
  const ua = navigator.userAgent;
  return _isWebKitResult = /AppleWebKit/.test(ua) && !/Chrome|Chromium|Android|jsdom|HappyDOM/.test(ua);
};
const touchListenerOptions = {
  capture: true,
  passive: true
};
class IosGesture {
  constructor(host) {
    this.host = host;
    this._touch = null;
    this.inMotion = () => this._touch !== null && this._touch.phase !== "lateFling";
    this.dragging = () => {
      var _a;
      return ((_a = this._touch) == null ? void 0 : _a.phase) === "down" && this._touch.moved;
    };
    this.tail = () => {
      var _a;
      return ((_a = this._touch) == null ? void 0 : _a.phase) === "tail" ? this._touch.moved ? "fling" : "tap" : null;
    };
    this.onScroll = ({
      isScrolling,
      ownReadBack,
      moved,
      external
    }) => {
      var _a, _b, _c;
      if (isScrolling && ((_a = this._touch) == null ? void 0 : _a.phase) === "tail") {
        this._openTail(this._touch.moved || !ownReadBack, false);
      } else if (((_b = this._touch) == null ? void 0 : _b.phase) === "lateFling") {
        if (this.host.now() > this._touch.until) {
          this._touch = null;
        } else if (external && isScrolling && moved) {
          this._openTail(true, false);
        }
      }
      if (!ownReadBack && isScrolling && moved && ((_c = this._touch) == null ? void 0 : _c.phase) === "down") {
        this._touch.moved = true;
        return true;
      }
      return false;
    };
    this.touchStart = () => {
      this.end();
      this._touch = { phase: "down", moved: false };
    };
    this.touchEnd = () => {
      var _a;
      const moved = ((_a = this._touch) == null ? void 0 : _a.phase) === "down" && this._touch.moved;
      this.end();
      this._openTail(moved, moved);
    };
    this.end = () => {
      var _a;
      const win = this.host.getWindow();
      if (((_a = this._touch) == null ? void 0 : _a.phase) === "tail" && win != null) {
        win.clearTimeout(this._touch.timerId);
      }
      this._touch = null;
    };
    this.listen = (target) => {
      const onTouchStart = () => this.touchStart();
      const onTouchEnd = () => this.touchEnd();
      target.addEventListener("touchstart", onTouchStart, touchListenerOptions);
      target.addEventListener("touchend", onTouchEnd, touchListenerOptions);
      target.addEventListener("touchcancel", onTouchEnd, touchListenerOptions);
      return () => {
        target.removeEventListener(
          "touchstart",
          onTouchStart,
          touchListenerOptions
        );
        target.removeEventListener("touchend", onTouchEnd, touchListenerOptions);
        target.removeEventListener(
          "touchcancel",
          onTouchEnd,
          touchListenerOptions
        );
        this.end();
      };
    };
    this._openTail = (moved, awaitingFling) => {
      const win = this.host.getWindow();
      if (win == null) return;
      this.end();
      const tail = {
        phase: "tail",
        moved,
        awaitingFling,
        // Only fires while this tail is current: `end` clears it otherwise.
        timerId: win.setTimeout(() => {
          if (this.host.tailStillMoving()) {
            this._openTail(tail.moved, tail.awaitingFling);
            return;
          }
          this._touch = tail.awaitingFling ? { phase: "lateFling", until: this.host.now() + 1e3 } : null;
          this.host.onTailClosed();
        }, 150)
      };
      this._touch = tail;
    };
  }
  get touch() {
    return this._touch;
  }
}
const getRect = (element) => {
  const { clientWidth, clientHeight } = element;
  return { width: clientWidth, height: clientHeight };
};
const createFrameQueue = (targetWindow) => {
  const ids2 = /* @__PURE__ */ new Set();
  return {
    schedule: (fn) => {
      const id = targetWindow.requestAnimationFrame(() => {
        ids2.delete(id);
        fn();
      });
      ids2.add(id);
    },
    cancel: () => {
      ids2.forEach((id) => targetWindow.cancelAnimationFrame(id));
      ids2.clear();
    }
  };
};
const defaultKeyExtractor = (index) => index;
const defaultRangeExtractor = (range) => {
  const overscan = range.overscan * Math.max(range.lanes ?? 1, 1);
  const start = Math.max(range.startIndex - overscan, 0);
  const end = Math.min(range.endIndex + overscan, range.count - 1);
  const len = end - start + 1;
  const arr = new Array(len);
  for (let i = 0; i < len; i++) {
    arr[i] = start + i;
  }
  return arr;
};
const observeElementRect = (instance, cb) => {
  const element = instance.scrollElement;
  if (!element) {
    return;
  }
  const targetWindow = instance.targetWindow;
  if (!targetWindow) {
    return;
  }
  const handler = (rect) => {
    const { width, height } = rect;
    cb({ width: Math.round(width), height: Math.round(height) });
  };
  handler(getRect(element));
  if (!targetWindow.ResizeObserver) {
    return () => {
    };
  }
  const frames = createFrameQueue(targetWindow);
  const observer = new targetWindow.ResizeObserver(() => {
    const run = () => {
      handler(getRect(element));
    };
    instance.options.useAnimationFrameWithResizeObserver ? frames.schedule(run) : run();
  });
  observer.observe(element, { box: "content-box" });
  return () => {
    observer.unobserve(element);
    frames.cancel();
  };
};
const addEventListenerOptions = {
  passive: true
};
const supportsScrollend = typeof window == "undefined" ? true : "onscrollend" in window;
const observeOffset = (instance, cb, readOffset) => {
  const element = instance.scrollElement;
  if (!element) {
    return;
  }
  const targetWindow = instance.targetWindow;
  if (!targetWindow) {
    return;
  }
  const registerScrollendEvent = instance.options.useScrollendEvent && supportsScrollend;
  let offset = 0;
  const fallback = registerScrollendEvent ? null : debounce(
    targetWindow,
    () => cb(readOffset(element), false),
    instance.options.isScrollingResetDelay
  );
  const createHandler = (isScrolling) => () => {
    offset = readOffset(element);
    fallback == null ? void 0 : fallback();
    cb(offset, isScrolling);
  };
  const handler = createHandler(true);
  const endHandler = createHandler(false);
  element.addEventListener("scroll", handler, addEventListenerOptions);
  if (registerScrollendEvent) {
    element.addEventListener("scrollend", endHandler, addEventListenerOptions);
  }
  return () => {
    element.removeEventListener("scroll", handler);
    if (registerScrollendEvent) {
      element.removeEventListener("scrollend", endHandler);
    }
    fallback == null ? void 0 : fallback.cancel();
  };
};
const observeElementOffset = (instance, cb) => observeOffset(instance, cb, (el) => {
  const { horizontal, isRtl } = instance.options;
  return horizontal ? el.scrollLeft * (isRtl && -1 || 1) : el.scrollTop;
});
const measureElement = (element, entry, instance) => {
  if (instance.options.useCachedMeasurements) {
    const index = instance.indexFromElement(element);
    const key = instance.options.getItemKey(index);
    return instance.itemSizeCache.get(key) ?? instance.options.estimateSize(index);
  }
  if (entry == null ? void 0 : entry.borderBoxSize) {
    const box = entry.borderBoxSize[0];
    if (box) {
      const size = Math.round(
        box[instance.options.horizontal ? "inlineSize" : "blockSize"]
      );
      return size;
    }
  }
  if (!entry) {
    const index = instance.indexFromElement(element);
    const key = instance.options.getItemKey(index);
    const cachedSize = instance.itemSizeCache.get(key);
    if (cachedSize !== void 0) {
      return cachedSize;
    }
  }
  return element[instance.options.horizontal ? "offsetWidth" : "offsetHeight"];
};
const scrollWithAdjustments = (offset, {
  adjustments = 0,
  behavior
}, instance) => {
  var _a;
  const { scrollElement, options } = instance;
  const adjustedOffset = offset + adjustments;
  const isRtl = options.horizontal && options.isRtl;
  (_a = scrollElement == null ? void 0 : scrollElement.scrollTo) == null ? void 0 : _a.call(scrollElement, {
    [options.horizontal ? "left" : "top"]: isRtl ? -adjustedOffset : adjustedOffset,
    behavior
  });
};
const elementScroll = scrollWithAdjustments;
const initialScrollPhase = (behavior, atTarget) => behavior === "smooth" ? atTarget ? "smoothLanded" : "smooth" : "instant";
const isSmoothScroll = (state) => (state == null ? void 0 : state.phase) === "smooth" || (state == null ? void 0 : state.phase) === "smoothLanded";
function isAppendWithTrim(prevCount, nextCount, getPreviousKey, getNextKey) {
  if (nextCount === 0) return false;
  const firstKey = getNextKey(0);
  const removedKeys = /* @__PURE__ */ new Set();
  let removedCount = 0;
  while (removedCount < prevCount) {
    const key = getPreviousKey(removedCount);
    if (key === firstKey) break;
    removedKeys.add(key);
    removedCount++;
  }
  const retainedCount = prevCount - removedCount;
  if (retainedCount === 0 || retainedCount >= nextCount) return false;
  for (let i = 0; i < retainedCount; i++) {
    if (getNextKey(i) !== getPreviousKey(removedCount + i)) return false;
  }
  for (let i = retainedCount; i < nextCount; i++) {
    if (removedKeys.has(getNextKey(i))) return false;
  }
  return true;
}
class Virtualizer {
  constructor(opts) {
    this.unsubs = [];
    this._ownInitialOffset = false;
    this._detachedFrom = null;
    this._lastSeenOffset = null;
    this.scrollElement = null;
    this.targetWindow = null;
    this.isScrolling = false;
    this._scrollState = null;
    this.measurementsCache = [];
    this._singleLaneMeasurements = null;
    this.itemSizeCache = /* @__PURE__ */ new Map();
    this.elementKeys = /* @__PURE__ */ new WeakMap();
    this.itemSizeCacheVersion = 0;
    this.builtMeasurementOptions = null;
    this.builtItemSizeCacheVersion = -1;
    this.pendingResizes = [];
    this.laneAssignments = /* @__PURE__ */ new Map();
    this.laneLastIndex = [];
    this.pendingMin = null;
    this.prevLanes = void 0;
    this.lanesChangedFlag = false;
    this.lanesSettling = false;
    this.initialMeasurementsCacheApplied = false;
    this.pendingScrollAnchor = null;
    this.scrollRect = null;
    this.scrollOffset = null;
    this.scrollDirection = null;
    this._holdOffset = 0;
    this._wheelTimer = null;
    this._edgeFlushFrame = null;
    this._reportedOverscroll = false;
    this._trailing = 0;
    this._drawnListEnd = Infinity;
    this._iosGesture = new IosGesture({
      getWindow: () => this.targetWindow,
      now: () => this.now(),
      // The end of a fling can move less than a pixel per scroll event, so
      // events can stop for 150ms while the fling is still running (seen on
      // an iPhone, 27.0.1). A command waiting for it would then be written
      // into the fling and overridden. The element having moved since the
      // last event means it has not ended: wait again. Not while our own
      // write has yet to report: that moved it.
      tailStillMoving: () => {
        const state = this.scrollState;
        if ((state == null ? void 0 : state.phase) !== "queued" || this.pendingWrite !== null) {
          return false;
        }
        const now = this._readElementOffset();
        if (now === null || this._lastElementOffset === null || Math.abs(now - this._lastElementOffset) < 1) {
          return false;
        }
        this._lastElementOffset = now;
        state.samples = [...state.samples ?? [], { t: this.now(), offset: now }];
        return true;
      },
      onTailClosed: () => {
        const state = this.scrollState;
        if ((state == null ? void 0 : state.phase) === "queued" && flingCaught(state.samples ?? [])) {
          this.scrollState = null;
        }
        this._flushHoldIfReady(true);
        this._writeAwaitingCommand();
        this._retryClampedAdjustment();
      }
    });
    this._lastElementOffset = null;
    this.pendingWrite = null;
    this._ownWriteAt = null;
    this._clampedAdjustment = null;
    this.elementsCache = /* @__PURE__ */ new Map();
    this._resizeBatch = null;
    this._dropQueued = false;
    this._remountedNodes = /* @__PURE__ */ new WeakSet();
    this._measuringRemount = false;
    this.now = () => {
      var _a, _b, _c;
      return ((_c = (_b = (_a = this.targetWindow) == null ? void 0 : _a.performance) == null ? void 0 : _b.now) == null ? void 0 : _c.call(_b)) ?? Date.now();
    };
    this.observer = /* @__PURE__ */ (() => {
      let _ro = null;
      let _frames = null;
      let delivering = false;
      let observeQueued = false;
      const pendingObservations = /* @__PURE__ */ new Set();
      const get = () => {
        if (_ro) {
          return _ro;
        }
        const targetWindow = this.targetWindow;
        if (!targetWindow || !targetWindow.ResizeObserver) {
          return null;
        }
        const frames = _frames = createFrameQueue(targetWindow);
        return _ro = new targetWindow.ResizeObserver((entries) => {
          const run = () => {
            const batch = { sync: false };
            this._resizeBatch = batch;
            try {
              entries.forEach(measureEntry);
            } finally {
              this._resizeBatch = null;
              if (batch.notify) {
                this.notify(batch.sync);
                this._noteClampMax();
                this._flushHoldIfReady(true);
                this._retryClampedAdjustment();
                this.measureElement(null);
              }
            }
          };
          if (this.options.useAnimationFrameWithResizeObserver) {
            frames.schedule(run);
          } else {
            queueMicrotask(() => {
              delivering = true;
              setTimeout(() => {
                delivering = false;
              });
            });
            delivering = true;
            try {
              run();
            } finally {
              delivering = false;
            }
          }
        });
      };
      const measureEntry = (entry) => {
        const node = entry.target;
        const index = this.indexFromElement(node);
        if (!node.isConnected) {
          this.observer.unobserve(node);
          const cacheKey2 = this.elementKeys.get(node);
          if (cacheKey2 !== void 0 && this.elementsCache.get(cacheKey2) === node) {
            this.elementsCache.delete(cacheKey2);
          }
          return;
        }
        if (!this.isIndexInRange(index)) return;
        if (this.shouldMeasureDuringScroll(index)) {
          this._measuringRemount = this._remountedNodes.delete(node);
          try {
            this.resizeItem(index, this.options.measureElement(node, entry, this));
          } finally {
            this._measuringRemount = false;
          }
        }
      };
      return {
        disconnect: () => {
          var _a;
          (_a = get()) == null ? void 0 : _a.disconnect();
          _frames == null ? void 0 : _frames.cancel();
          pendingObservations.clear();
          observeQueued = false;
          _ro = null;
          _frames = null;
        },
        observe: (target) => {
          const observer = get();
          if (!observer) return;
          if (!delivering) {
            observer.observe(target, { box: "border-box" });
            return;
          }
          pendingObservations.add(target);
          if (!observeQueued) {
            observeQueued = true;
            _frames == null ? void 0 : _frames.schedule(() => {
              observeQueued = false;
              pendingObservations.forEach((node) => {
                if (node.isConnected) _ro == null ? void 0 : _ro.observe(node, { box: "border-box" });
              });
              pendingObservations.clear();
            });
          }
        },
        unobserve: (target) => {
          var _a;
          pendingObservations.delete(target);
          (_a = get()) == null ? void 0 : _a.unobserve(target);
        },
        isDelivering: () => delivering,
        asDelivery: (fn) => {
          const prev = delivering;
          delivering = true;
          try {
            fn();
          } finally {
            delivering = prev;
          }
        }
      };
    })();
    this.range = null;
    this.setOptions = (opts2) => {
      var _a, _b;
      const merged = {
        debug: false,
        initialOffset: 0,
        overscan: 1,
        paddingStart: 0,
        paddingEnd: 0,
        scrollPaddingStart: 0,
        scrollPaddingEnd: 0,
        horizontal: false,
        getItemKey: defaultKeyExtractor,
        rangeExtractor: defaultRangeExtractor,
        onChange: () => {
        },
        measureElement,
        initialRect: { width: 0, height: 0 },
        scrollMargin: 0,
        gap: 0,
        indexAttribute: "data-index",
        initialMeasurementsCache: [],
        lanes: 1,
        anchorTo: "start",
        followOnAppend: false,
        scrollEndThreshold: 1,
        isScrollingResetDelay: 150,
        enabled: true,
        isRtl: false,
        useScrollendEvent: false,
        useAnimationFrameWithResizeObserver: false,
        laneAssignmentMode: "estimate",
        useCachedMeasurements: false
      };
      for (const key in opts2) {
        const v = opts2[key];
        if (v !== void 0) merged[key] = v;
      }
      this._ownInitialOffset = opts2.initialOffset !== void 0;
      const prevOptions = this.options;
      let anchor = null;
      let followOnAppend = null;
      let edgeKeysChanged = false;
      if (prevOptions !== void 0 && prevOptions.enabled && merged.enabled && merged.anchorTo === "end" && this.scrollElement !== null) {
        const prevCount = prevOptions.count;
        const nextCount = merged.count;
        const fromPending = prevOptions.lanes === 1 && this.canShiftFromPendingResizes();
        const measurements = fromPending ? this.measurementsCache : this.getMeasurements();
        const previousItems = ((_a = this._singleLaneMeasurements) == null ? void 0 : _a.items) ?? measurements;
        const getPreviousKey = (index) => getMeasurementKey(previousItems[index]);
        const prevFirstKey = prevCount > 0 ? getPreviousKey(0) : null;
        const prevLastKey = prevCount > 0 ? getPreviousKey(prevCount - 1) : null;
        const didCountChange = nextCount !== prevCount;
        const didEdgeKeysChange = didCountChange || prevCount > 0 && nextCount > 0 && (merged.getItemKey(0) !== prevFirstKey || merged.getItemKey(nextCount - 1) !== prevLastKey);
        const didPaddingStartChange = merged.paddingStart !== prevOptions.paddingStart;
        const didGetItemKeyChange = merged.getItemKey !== prevOptions.getItemKey && merged.scrollMargin === prevOptions.scrollMargin && this.scrollState === null && this.pendingScrollAnchor === null && this._clampedAdjustment === null;
        if (didEdgeKeysChange || didPaddingStartChange || didGetItemKeyChange) {
          edgeKeysChanged = didEdgeKeysChange;
          let item = prevCount > 0 ? fromPending ? this.pendingItemForOffset(this.getScrollOffset()) : this.getVirtualItemForOffset(this.getScrollOffset()) ?? measurements[0] : null;
          while (item && !fromPending && measurements[item.index].size === 0 && ((_b = measurements[item.index + 1]) == null ? void 0 : _b.start) === item.start) {
            item = measurements[item.index + 1];
          }
          if (item) {
            anchor = [
              item.key,
              this.getScrollOffset() - item.start,
              item.start,
              item.index
            ];
          }
          const behavior = merged.followOnAppend === true ? "auto" : merged.followOnAppend || null;
          if (behavior && nextCount > 0 && // The key check first: `isAtEnd` reads the element's layout, and
          // a new `getItemKey` brings every render here.
          (prevCount === 0 || merged.getItemKey(nextCount - 1) !== prevLastKey) && this.isAtEnd(prevOptions.scrollEndThreshold)) {
            if (nextCount > prevCount || isAppendWithTrim(
              prevCount,
              nextCount,
              getPreviousKey,
              merged.getItemKey
            )) {
              followOnAppend = behavior;
            }
          }
        }
      }
      this.options = merged;
      if (edgeKeysChanged) {
        this.pendingMin = 0;
        this.itemSizeCacheVersion++;
      }
      let anchorDelta = null;
      if (anchor && this.scrollOffset !== null && !this._awaitingCommandReadBack()) {
        const [anchorKey, anchorOffset, anchorStart, anchorIndex] = anchor;
        const newMeasurements = this.getMeasurements();
        const { count: count2, getItemKey } = this.options;
        let idx = anchorIndex < count2 && getItemKey(anchorIndex) === anchorKey ? anchorIndex : 0;
        while (idx < count2 && getItemKey(idx) !== anchorKey) {
          idx++;
        }
        if (idx < count2) {
          const anchorItem = newMeasurements[idx];
          if (anchorItem && (edgeKeysChanged || Math.abs(anchorItem.start - anchorStart) > 0.01)) {
            const newOffset = Math.max(0, anchorItem.start + anchorOffset);
            if (!followOnAppend && newOffset !== this.scrollOffset) {
              anchorDelta = newOffset - this.scrollOffset;
              this.scrollOffset = newOffset;
            }
          }
        }
      }
      if (followOnAppend) {
        this.pendingScrollAnchor = { kind: "follow", behavior: followOnAppend };
      } else if (anchorDelta !== null) {
        if (this._canWriteScroll()) {
          this.pendingScrollAnchor = { kind: "anchor", delta: anchorDelta };
        } else {
          this._holdOffset += anchorDelta;
          this._followAnchor(anchorDelta);
        }
      }
    };
    this.notify = (sync) => {
      var _a, _b;
      (_b = (_a = this.options).onChange) == null ? void 0 : _b.call(_a, this, sync);
    };
    this.maybeNotify = memo(
      () => {
        this.calculateRange();
        return [
          this.isScrolling,
          this.range ? this.range.startIndex : null,
          this.range ? this.range.endIndex : null
        ];
      },
      (isScrolling) => {
        this.notify(isScrolling);
      },
      {
        key: false,
        debug: () => this.options.debug,
        initialDeps: [
          this.isScrolling,
          this.range ? this.range.startIndex : null,
          this.range ? this.range.endIndex : null
        ]
      }
    );
    this.cleanup = () => {
      var _a;
      this.unsubs.filter(Boolean).forEach((d) => d());
      this.unsubs = [];
      this.scrollState = null;
      this.observer.disconnect();
      if (this.rafId != null && this.targetWindow) {
        this.targetWindow.cancelAnimationFrame(this.rafId);
        this.rafId = null;
      }
      (_a = this._momentumStop) == null ? void 0 : _a.restore();
      this._momentumStop = null;
      this.isScrolling = false;
      this.scrollDirection = null;
      this._holdOffset = 0;
      if (this.targetWindow) {
        if (this._wheelTimer !== null) {
          this.targetWindow.clearTimeout(this._wheelTimer);
        }
        if (this._edgeFlushFrame !== null) {
          this.targetWindow.cancelAnimationFrame(this._edgeFlushFrame);
        }
      }
      this._wheelTimer = null;
      this._edgeFlushFrame = null;
      this._reportedOverscroll = false;
      this._trailing = 0;
      this._clampedAdjustment = null;
      this.pendingWrite = null;
      this._ownWriteAt = null;
      if (this.scrollElement !== null) this._detachedFrom = this.scrollElement;
      this.scrollElement = null;
      this.targetWindow = null;
    };
    this._didMount = () => {
      return () => {
        this.cleanup();
      };
    };
    this._willUpdate = () => {
      var _a;
      const scrollElement = this.options.enabled ? this.options.getScrollElement() : null;
      if (this.scrollElement !== scrollElement) {
        this.cleanup();
        if (!scrollElement) {
          this.maybeNotify();
          return;
        }
        this.scrollElement = scrollElement;
        if (this.scrollElement && "ownerDocument" in this.scrollElement) {
          this.targetWindow = this.scrollElement.ownerDocument.defaultView;
        } else {
          this.targetWindow = ((_a = this.scrollElement) == null ? void 0 : _a.window) ?? null;
        }
        if (!this._ownInitialOffset) {
          const offset = this._readElementOffset();
          if (offset !== null) this.scrollOffset = offset;
        } else if (scrollElement === this._detachedFrom && this.scrollOffset !== null) {
          const offset = this._readElementOffset();
          if (offset !== null && this._lastSeenOffset !== null && Math.abs(offset - this._lastSeenOffset) > 1) {
            this.scrollOffset = offset;
          }
        }
        this._detachedFrom = null;
        this.elementsCache.forEach((cached) => {
          this.observer.observe(cached);
        });
        let observing = false;
        this.unsubs.push(
          this.options.observeElementRect(this, (rect) => {
            if (this.options.useCachedMeasurements) return;
            this.scrollRect = rect;
            this.maybeNotify();
            if (observing) this.measureElement(null);
          })
        );
        observing = true;
        this.unsubs.push(
          this.options.observeElementOffset(this, (offset, isScrolling) => {
            var _a2, _b, _c, _d;
            const elementMax = isScrolling ? this._elementMaxScrollOffset() : null;
            this._readTrailing(elementMax);
            const wasOverscrolled = this._reportedOverscroll;
            this._reportedOverscroll = offset < 0 || elementMax !== null && offset > elementMax + 1;
            const elementOffset = offset;
            this._lastElementOffset = elementOffset;
            this._lastSeenOffset = this._readElementOffset();
            offset = this._toLayoutOffset(offset);
            const kind = this._classifyScrollEvent(
              offset,
              isScrolling,
              elementMax
            );
            if (kind === "spurious") return;
            if (kind === "readBack") {
              offset = this.pendingWrite.target;
            } else if (kind === "clampedReadBack" && ((_a2 = this.scrollState) == null ? void 0 : _a2.index) != null && // Not `elementMax`: an adapter can report the read-back at rest.
            offset < this.getMaxScrollOffset() - 1.5) {
              this.scrollState.lastTargetOffset = offset;
              this.scrollState.targetClamped = true;
            } else if (externalRetiresCommand({
              kind,
              offset,
              command: this.scrollState,
              target: () => this.getScrollStateTarget(this.scrollState),
              prevOffset: this.getScrollOffset(),
              maxOffset: () => this.getMaxScrollOffset()
            })) {
              this.scrollState = null;
            }
            this.pendingWrite = null;
            if (kind === "readBack" || kind === "clampedReadBack" || kind === "clampedEcho") {
              this._ownWriteAt = offset;
            } else if (kind !== "restEcho") {
              this._ownWriteAt = null;
            }
            if (this._clampedAdjustment !== null && Math.abs(offset - this._clampedAdjustment.maxAtWrite) >= 1.5) {
              this._clampedAdjustment = null;
            }
            const prevOffset = this.getScrollOffset();
            const prevDirection = this.scrollDirection;
            this.scrollDirection = isScrolling ? prevOffset === offset ? this.scrollDirection : prevOffset < offset ? "forward" : "backward" : null;
            this.scrollOffset = offset;
            this.isScrolling = isScrolling;
            const queued = this.scrollState;
            if ((queued == null ? void 0 : queued.phase) === "queued" && kind === "external" && isScrolling) {
              if (wasOverscrolled || this._reportedOverscroll) {
                queued.samples = [];
              } else {
                const t = this.now();
                queued.samples = [
                  ...(queued.samples ?? []).filter(
                    (sample) => t - sample.t <= 200
                  ),
                  { t, offset: elementOffset }
                ];
                if (prevDirection !== null && this.scrollDirection !== prevDirection || flingSpedUp(queued.samples)) {
                  this.scrollState = null;
                }
              }
            }
            if (this._iosGesture.onScroll({
              isScrolling,
              ownReadBack: kind === "readBack",
              moved: offset !== prevOffset,
              // Neither our write's read-back nor a frame of our smooth
              // animation: the user or a fling moved it.
              external: kind === "external" && ((_b = this.scrollState) == null ? void 0 : _b.phase) !== "smooth" && ((_c = this.scrollState) == null ? void 0 : _c.phase) !== "smoothFinishing"
            }) && // The user scrolls: a command still waiting for the tail is
            // theirs to override, like a written one would be.
            ((_d = this.scrollState) == null ? void 0 : _d.phase) === "queued") {
              this.scrollState = null;
            }
            this._flushHoldIfReady(true);
            this._flushHoldAtTop();
            if (this.scrollState) {
              this.scheduleScrollReconcile();
            }
            this.maybeNotify();
          })
        );
        if ("addEventListener" in this.scrollElement) {
          const target = this.scrollElement;
          this.unsubs.push(this._iosGesture.listen(target));
          if (isWebKit()) {
            const onWheel = () => {
              const win = this.targetWindow;
              if (win === null) return;
              if (this._wheelTimer !== null) win.clearTimeout(this._wheelTimer);
              this._wheelTimer = win.setTimeout(() => {
                this._wheelTimer = null;
                this._flushHoldIfReady(true);
                this._retryClampedAdjustment();
              }, 150);
              this._flushHoldAtTop();
            };
            target.addEventListener("wheel", onWheel, addEventListenerOptions);
            this.unsubs.push(() => target.removeEventListener("wheel", onWheel));
          }
        }
        this._scrollToOffset(this.getScrollOffset());
        this._readTrailing(this._elementMaxScrollOffset());
        this.maybeNotify();
      } else if (!this.isScrolling && this.options.anchorTo !== "end") {
        this._adoptSilentReset();
      }
      this._noteClampMax();
      const anchor = this.pendingScrollAnchor;
      this.pendingScrollAnchor = null;
      if (anchor && this.scrollElement && this.options.enabled) {
        if (anchor.kind === "anchor") {
          this._clampedAdjustment = this._clampedBy(this.getScrollOffset());
          if (!this._canWriteScroll()) {
            this._holdOffset += anchor.delta;
            this._followAnchor(anchor.delta);
            this.notify(false);
          } else if (isSmoothScroll(this.scrollState) && !this._landedBeforeAnchor(this.scrollState, anchor.delta)) {
            this._clampedAdjustment = null;
          } else {
            this._followAnchor(anchor.delta);
            this._scrollToOffset(this.getScrollOffset());
          }
        } else {
          const replaced = this.scrollState;
          const onSettled = (replaced == null ? void 0 : replaced.toEnd) ? replaced.onSettled : void 0;
          if (replaced && onSettled) replaced.onSettled = void 0;
          this.scrollToEnd({ behavior: anchor.behavior, onSettled });
        }
      }
      this._flushHoldIfReady(false);
      this._retryClampedAdjustment(true);
    };
    this._classifyScrollEvent = (offset, isScrolling, elementMax) => {
      var _a;
      return classifyScrollEvent({
        offset,
        isScrolling,
        elementMax,
        holdOffset: this._holdOffset,
        scrollOffset: this.scrollOffset,
        pendingWrite: this.pendingWrite,
        clampedMaxAtWrite: ((_a = this._clampedAdjustment) == null ? void 0 : _a.maxAtWrite) ?? null,
        ownWriteAt: this._ownWriteAt
      });
    };
    this._retryClampedAdjustment = (committed = false) => {
      if (!this.scrollElement || !this.options.enabled || !this._canWriteScroll()) {
        return;
      }
      const clamped = this._clampedAdjustment;
      if (clamped !== null) {
        const { target: target2, maxAtWrite } = clamped;
        const max2 = this.getMaxScrollOffset();
        if (max2 > maxAtWrite + 0.5) {
          this._clampedAdjustment = target2 > max2 + 0.5 ? { target: target2, maxAtWrite: max2 } : null;
          this._scrollToOffset(target2);
          return;
        }
      }
      const target = (clamped == null ? void 0 : clamped.target) ?? this.scrollOffset;
      if (committed && target !== null && (clamped !== null || target > 0 && this._holdOffset === 0) && this._isUnscrollable()) {
        this._clampedAdjustment = null;
        const moved = this.scrollOffset !== null && this.scrollOffset > 0;
        if (moved) {
          this.scrollOffset = 0;
        }
        if (this.pendingWrite !== null && approxEqual(this.pendingWrite.target, target)) {
          this.pendingWrite.target = 0;
        }
        if (this.scrollState !== null && this.scrollState.index == null) {
          this.scrollState.lastTargetOffset = 0;
        }
        if (moved) this.notify(false);
      }
    };
    this._writeAwaitingCommand = () => {
      const state = this.scrollState;
      if (state === null || state.phase !== "queued") return;
      const { behavior } = state;
      this.getMeasurements();
      if (state.index != null && state.align === "auto") {
        state.autoEdge = this.getAutoEdge(state.index);
      }
      const offset = this.getScrollStateTarget(state);
      state.lastTargetOffset = offset;
      state.targetClamped = this._isShortOfLayout(state, offset);
      this._clampedAdjustment = null;
      state.phase = initialScrollPhase(
        behavior,
        state.index != null && approxEqual(offset, this.getScrollOffset())
      );
      this._scrollToOffset(offset, { behavior });
      this.scheduleScrollReconcile();
    };
    this._readElementOffset = () => {
      const el = this.scrollElement;
      if (el == null) return null;
      const { horizontal, isRtl } = this.options;
      if (typeof el.scrollTop === "number") {
        return horizontal ? el.scrollLeft * (isRtl && -1 || 1) : el.scrollTop;
      }
      if (typeof el.scrollY === "number") {
        return horizontal ? el.scrollX * (isRtl && -1 || 1) : el.scrollY;
      }
      return null;
    };
    this._adoptSilentReset = () => {
      if ((this._lastSeenOffset ?? 0) <= 1 || this._readElementOffset() !== 0 || (this._elementMaxScrollOffset() ?? 0) <= 0) {
        return;
      }
      this._lastSeenOffset = 0;
      this.scrollOffset = this._toLayoutOffset(0);
      this.maybeNotify();
    };
    this._canWriteScroll = () => !(isIOSWebKit() && this._iosGesture.inMotion()) && !this._reportedOverscroll && this._wheelTimer === null;
    this._holdAtTop = () => {
      if (this._holdOffset === 0) return false;
      const offset = this._readElementOffset();
      return offset !== null && Math.min(offset, offset + this._holdOffset) < this.options.scrollMargin + 1;
    };
    this._flushHoldAtTop = () => {
      const win = this.targetWindow;
      if (win === null || this._wheelTimer === null || this._edgeFlushFrame !== null || !this._holdAtTop()) {
        return;
      }
      this._edgeFlushFrame = win.requestAnimationFrame(() => {
        this._edgeFlushFrame = win.requestAnimationFrame(() => {
          this._edgeFlushFrame = null;
          if (this._wheelTimer === null || !this._holdAtTop()) return;
          win.clearTimeout(this._wheelTimer);
          this._wheelTimer = null;
          this._flushHoldIfReady(true);
          this._retryClampedAdjustment();
        });
      });
    };
    this._flushHoldIfReady = (sync) => {
      var _a;
      if (this._holdOffset === 0) return;
      if (!this.scrollElement || !this.options.enabled) return;
      if (!this._canWriteScroll()) return;
      if (((_a = this.scrollState) == null ? void 0 : _a.phase) === "smooth") return;
      this._holdOffset = 0;
      if (this.scrollOffset !== null && this.scrollOffset < 0) {
        this.scrollOffset = 0;
      }
      this.notify(sync);
      const target = this.getCommandWrittenOffset() ?? this.getScrollOffset();
      this._clampedAdjustment = this._clampedBy(target);
      this._scrollToOffset(target);
    };
    this.rafId = null;
    this.getSize = () => {
      if (!this.options.enabled) {
        this.scrollRect = null;
        return 0;
      }
      this.scrollRect = this.scrollRect ?? this.options.initialRect;
      return this.scrollRect[this.options.horizontal ? "width" : "height"];
    };
    this.getScrollOffset = () => {
      if (!this.options.enabled) {
        this.scrollOffset = null;
        return 0;
      }
      this.scrollOffset = this.scrollOffset ?? (typeof this.options.initialOffset === "function" ? this.options.initialOffset(this) : this.options.initialOffset);
      return this.scrollOffset;
    };
    this.getMeasurementOptions = memo(
      () => [
        this.options.count,
        this.options.paddingStart,
        this.options.scrollMargin,
        this.options.getItemKey,
        this.options.enabled,
        this.options.lanes,
        this.options.laneAssignmentMode,
        this.options.gap
      ],
      (count2, paddingStart, scrollMargin, getItemKey, enabled, lanes, laneAssignmentMode, gap) => {
        const lanesChanged = this.prevLanes !== void 0 && this.prevLanes !== lanes;
        if (lanesChanged) {
          this.lanesChangedFlag = true;
        }
        this.prevLanes = lanes;
        this.pendingMin = null;
        return {
          count: count2,
          paddingStart,
          scrollMargin,
          getItemKey,
          enabled,
          lanes,
          laneAssignmentMode,
          gap
        };
      },
      {
        key: false
      }
    );
    this.laneKey = (index, key) => this.options.laneAssignmentMode === "measured" ? key : index;
    this.isIndexInRange = (index) => index >= 0 && index < this.options.count;
    this.getMeasurements = memo(
      () => [this.getMeasurementOptions(), this.itemSizeCacheVersion],
      (measurementOptions, itemSizeCacheVersion) => {
        var _a;
        const {
          count: count2,
          paddingStart,
          scrollMargin,
          getItemKey,
          enabled,
          lanes,
          laneAssignmentMode,
          gap
        } = measurementOptions;
        const shiftResizes = lanes === 1 && this.pendingResizes.length > 0 && this.canShiftFromPendingResizes() && this.pendingResizes.every(
          ({ index }) => getMeasurementKey(this._singleLaneMeasurements.items[index]) === getItemKey(index)
        ) ? this.pendingResizes : null;
        this.builtMeasurementOptions = measurementOptions;
        this.builtItemSizeCacheVersion = itemSizeCacheVersion;
        this.pendingResizes = [];
        const itemSizeCache = this.itemSizeCache;
        if (!enabled) {
          this.measurementsCache = [];
          this._singleLaneMeasurements = null;
          this.itemSizeCache.clear();
          this.laneAssignments.clear();
          this.initialMeasurementsCacheApplied = false;
          return [];
        }
        if (laneAssignmentMode === "estimate" && this.laneAssignments.size > count2) {
          for (const index of this.laneAssignments.keys()) {
            if (typeof index === "number" && index >= count2) {
              this.laneAssignments.delete(index);
            }
          }
        }
        if (this.lanesChangedFlag) {
          this.lanesChangedFlag = false;
          this.lanesSettling = true;
          this.measurementsCache = [];
          this._singleLaneMeasurements = null;
          this.itemSizeCache.clear();
          this.laneAssignments.clear();
          this.pendingMin = null;
        }
        if (!this.initialMeasurementsCacheApplied && this.measurementsCache.length === 0 && !this.lanesSettling) {
          this.initialMeasurementsCacheApplied = true;
          this.measurementsCache = this.options.initialMeasurementsCache;
          this.measurementsCache.forEach((item) => {
            this.itemSizeCache.set(item.key, item.size);
            if (lanes > 1 && (laneAssignmentMode === "measured" || item.index >= lanes) && item.index < count2 && Number.isInteger(item.lane) && item.lane >= 0 && item.lane < lanes && getItemKey(item.index) === item.key) {
              this.laneAssignments.set(
                this.laneKey(item.index, item.key),
                item.lane
              );
            }
          });
        }
        const min2 = this.lanesSettling ? 0 : this.pendingMin ?? 0;
        this.pendingMin = null;
        if (this.lanesSettling && this.measurementsCache.length === count2) {
          this.lanesSettling = false;
        }
        if (lanes === 1 && shiftResizes) {
          const { flat, items, built } = this._singleLaneMeasurements;
          const indices = Array.from(
            new Set(shiftResizes.map((resize) => resize.index))
          ).sort((a, b) => a - b);
          const deltas = indices.map((index) => {
            const measured = itemSizeCache.get(getMeasurementKey(items[index]));
            const size = typeof measured === "number" ? measured : this.options.estimateSize(index);
            const delta = size - flat[index * 2 + 1];
            flat[index * 2 + 1] = size;
            return delta;
          });
          let shift = 0;
          for (let k = 0; k < indices.length; k++) {
            shift += deltas[k];
            if (shift === 0) continue;
            const end = k + 1 < indices.length ? indices[k + 1] + 1 : count2;
            for (let i = indices[k] + 1; i < end; i++) flat[i * 2] += shift;
          }
          let kept = 0;
          for (const index of built) {
            if (index < indices[0]) built[kept++] = index;
            else items[index] = getMeasurementKey(items[index]);
          }
          built.length = kept;
          this._singleLaneMeasurements = { flat, items, built };
          const view = createLazyMeasurementsView(items, flat, built);
          this.measurementsCache = view;
          return view;
        }
        if (lanes === 1) {
          const need = count2 * 2;
          let flat = (_a = this._singleLaneMeasurements) == null ? void 0 : _a.flat;
          if (!flat || flat.length < need) {
            const next = new Float64Array(need);
            if (flat && min2 > 0) next.set(flat.subarray(0, min2 * 2));
            flat = next;
          }
          const items = min2 === 0 ? new Array(count2) : this._singleLaneMeasurements.items.slice();
          let runningStart;
          if (min2 === 0) {
            runningStart = paddingStart + scrollMargin;
          } else {
            const prevIdx = min2 - 1;
            runningStart = flat[prevIdx * 2] + flat[prevIdx * 2 + 1] + gap;
          }
          for (let i = min2; i < count2; i++) {
            const key = getItemKey(i);
            items[i] = key;
            const measuredSize = itemSizeCache.get(key);
            const size = typeof measuredSize === "number" ? measuredSize : this.options.estimateSize(i);
            flat[i * 2] = runningStart;
            flat[i * 2 + 1] = size;
            runningStart += size + gap;
          }
          const built = min2 === 0 ? [] : this._singleLaneMeasurements.built.filter((index) => index < min2);
          this._singleLaneMeasurements = { flat, items, built };
          const view = createLazyMeasurementsView(items, flat, built);
          this.measurementsCache = view;
          return view;
        }
        const measurements = this.measurementsCache.slice(0, min2);
        const laneLastIndex = new Array(lanes).fill(
          void 0
        );
        const laneEnds = new Float64Array(lanes);
        let filledLanes = 0;
        for (let m = 0; m < min2; m++) {
          const item = measurements[m];
          if (item) {
            if (laneLastIndex[item.lane] === void 0) filledLanes++;
            laneLastIndex[item.lane] = m;
            laneEnds[item.lane] = item.end;
          }
        }
        for (let i = min2; i < count2; i++) {
          const key = getItemKey(i);
          const laneKey = this.laneKey(i, key);
          const cachedLane = this.laneAssignments.get(laneKey);
          let lane;
          let start;
          const shouldCacheLane = laneAssignmentMode === "estimate" || itemSizeCache.has(key);
          if (cachedLane !== void 0 && this.options.lanes > 1) {
            lane = cachedLane;
            const prevIndex = laneLastIndex[lane];
            const prevInLane = prevIndex !== void 0 ? measurements[prevIndex] : void 0;
            start = prevInLane ? prevInLane.end + gap : paddingStart + scrollMargin;
          } else if (filledLanes === lanes) {
            let bestLane = 0;
            let bestEnd = laneEnds[0];
            let bestIdx = laneLastIndex[0];
            for (let l = 1; l < lanes; l++) {
              const e = laneEnds[l];
              if (e < bestEnd || e === bestEnd && laneLastIndex[l] < bestIdx) {
                bestLane = l;
                bestEnd = e;
                bestIdx = laneLastIndex[l];
              }
            }
            lane = bestLane;
            start = bestEnd + gap;
            if (shouldCacheLane) {
              this.laneAssignments.set(laneKey, lane);
            }
          } else {
            lane = laneLastIndex.indexOf(void 0);
            start = paddingStart + scrollMargin;
            if (shouldCacheLane) {
              this.laneAssignments.set(laneKey, lane);
            }
          }
          const measuredSize = itemSizeCache.get(key);
          const size = typeof measuredSize === "number" ? measuredSize : this.options.estimateSize(i);
          const end = start + size;
          measurements[i] = {
            index: i,
            start,
            size,
            end,
            key,
            lane
          };
          if (laneLastIndex[lane] === void 0) filledLanes++;
          laneLastIndex[lane] = i;
          laneEnds[lane] = end;
        }
        this.measurementsCache = measurements;
        this.laneLastIndex = laneLastIndex;
        return measurements;
      },
      {
        key: false,
        debug: () => this.options.debug
      }
    );
    this.calculateRange = memo(
      () => [
        this.getMeasurements(),
        this.getSize(),
        this.getScrollOffset(),
        this.options.lanes,
        // scrollOffset is measured in the scroll element and the layout total
        // from the list start, so the list ends scrollMargin further down.
        this._getLayoutTotalSize() + this.options.scrollMargin,
        this._trailing
      ],
      (measurements, outerSize, scrollOffset, lanes, listEnd, trailing) => {
        if (measurements.length === 0 || outerSize === 0) {
          this.range = null;
          return null;
        }
        const maxScrollOffset = Math.max(listEnd + trailing - outerSize, 0);
        this.range = calculateRangeImpl(
          measurements,
          outerSize,
          Math.min(scrollOffset, maxScrollOffset),
          lanes,
          // Pass the typed array so binary search + forward-walk can read
          // start/end directly from Float64Array, skipping the Proxy traps.
          lanes === 1 && this._singleLaneMeasurements !== null ? this._singleLaneMeasurements.flat : null,
          this.laneLastIndex
        );
        return this.range;
      },
      {
        key: false,
        debug: () => this.options.debug
      }
    );
    this.getVirtualIndexes = memo(
      () => {
        let startIndex = null;
        let endIndex = null;
        const range = this.calculateRange();
        if (range) {
          startIndex = range.startIndex;
          endIndex = range.endIndex;
        }
        this.maybeNotify.updateDeps([this.isScrolling, startIndex, endIndex]);
        return [
          this.options.rangeExtractor,
          this.options.overscan,
          this.options.count,
          startIndex,
          endIndex,
          this.options.lanes
        ];
      },
      (rangeExtractor, overscan, count2, startIndex, endIndex, lanes) => {
        return startIndex === null || endIndex === null ? [] : rangeExtractor({
          startIndex,
          endIndex,
          overscan,
          count: count2,
          lanes
        });
      },
      {
        key: false,
        debug: () => this.options.debug
      }
    );
    this.indexFromElement = (node) => {
      const attributeName = this.options.indexAttribute;
      const indexStr = node.getAttribute(attributeName);
      if (!indexStr) {
        console.warn(
          `Missing attribute name '${attributeName}={index}' on measured element.`
        );
        return -1;
      }
      return parseInt(indexStr, 10);
    };
    this.shouldMeasureDuringScroll = (index) => {
      var _a, _b;
      if (((_a = this.scrollState) == null ? void 0 : _a.phase) !== "smooth") {
        return true;
      }
      const scrollIndex = this.scrollState.index ?? ((_b = this.getVirtualItemForOffset(this.scrollState.lastTargetOffset)) == null ? void 0 : _b.index);
      if (scrollIndex !== void 0 && this.range) {
        const bufferSize = Math.max(
          this.options.overscan,
          Math.ceil((this.range.endIndex - this.range.startIndex) / 2)
        );
        const minIndex = Math.max(0, scrollIndex - bufferSize);
        const maxIndex = Math.min(
          this.options.count - 1,
          scrollIndex + bufferSize
        );
        return index >= minIndex && index <= maxIndex;
      }
      return true;
    };
    this.remeasureMountedRows = () => {
      this.elementsCache.forEach((node) => {
        this.observer.unobserve(node);
        this.observer.observe(node);
      });
    };
    this.dropDisconnected = () => {
      this.elementsCache.forEach((cached, key) => {
        if (!cached.isConnected) {
          this.observer.unobserve(cached);
          this.elementsCache.delete(key);
        }
      });
    };
    this.measureElement = (node) => {
      if (!node) {
        this.dropDisconnected();
        if (!this._dropQueued) {
          this._dropQueued = true;
          queueMicrotask(() => {
            this._dropQueued = false;
            this.dropDisconnected();
          });
        }
        return;
      }
      if (!node.isConnected && !node.getAttribute(this.options.indexAttribute)) {
        const delivering = this.observer.isDelivering();
        queueMicrotask(() => {
          if (!node.getAttribute(this.options.indexAttribute)) {
            this.indexFromElement(node);
          } else if (delivering) {
            this.observer.asDelivery(() => this.measureElement(node));
          } else {
            this.measureElement(node);
          }
        });
        return;
      }
      const index = this.indexFromElement(node);
      if (!this.isIndexInRange(index)) return;
      const key = this.options.getItemKey(index);
      const prevNode = this.elementsCache.get(key);
      if (prevNode !== node) {
        if (prevNode) {
          this.observer.unobserve(prevNode);
        }
        const prevKey = this.elementKeys.get(node);
        if (prevKey !== void 0 && this.elementsCache.get(prevKey) === node) {
          this.elementsCache.delete(prevKey);
          this.observer.unobserve(node);
        }
        this.observer.observe(node);
        this.elementsCache.set(key, node);
        this.elementKeys.set(node, key);
        if (prevKey !== void 0) {
          this._remountedNodes.delete(node);
        } else if (prevNode === void 0 && this.itemSizeCache.has(key)) {
          this._remountedNodes.add(node);
        }
      }
      if (node.isConnected && (!this.isScrolling || this.scrollState) && this.shouldMeasureDuringScroll(index)) {
        this.resizeItem(index, this.options.measureElement(node, void 0, this));
      }
    };
    this.onlyPendingResizesSinceBuild = () => this.itemSizeCacheVersion === this.builtItemSizeCacheVersion + this.pendingResizes.length;
    this.canShiftFromPendingResizes = () => (this.options.lanes === 1 ? this._singleLaneMeasurements !== null : this.options.laneAssignmentMode === "estimate") && !this.lanesChangedFlag && !this.lanesSettling && this.getMeasurementOptions() === this.builtMeasurementOptions && this.onlyPendingResizesSinceBuild();
    this.callbackItem = (index, key, start, size) => {
      const cached = this.measurementsCache[index];
      if (cached && cached.start === start && cached.size === size) return cached;
      return {
        index,
        key,
        start,
        size,
        end: start + size,
        lane: (cached == null ? void 0 : cached.lane) ?? 0
      };
    };
    this.resizeItem = (index, size) => {
      var _a, _b, _c, _d;
      if (!this.isIndexInRange(index)) return;
      if (this.getMeasurementOptions() !== this.builtMeasurementOptions || !this.onlyPendingResizesSinceBuild()) {
        this.getMeasurements();
      }
      let startShift = 0;
      const lane = this.options.lanes === 1 ? 0 : ((_a = this.measurementsCache[index]) == null ? void 0 : _a.lane) ?? 0;
      const endFromPending = this.options.anchorTo === "end" && this.options.lanes === 1 && !isSmoothScroll(this.scrollState) && this.canShiftFromPendingResizes();
      let pendingDelta = 0;
      if (((_b = this._resizeBatch) == null ? void 0 : _b.sync) || endFromPending) {
        if (this.canShiftFromPendingResizes()) {
          for (const resize of this.pendingResizes) {
            if (resize.index < index && resize.lane === lane) {
              startShift += resize.delta;
            }
            pendingDelta += resize.delta;
          }
        } else {
          this.getMeasurements();
        }
      }
      let cachedSize;
      let itemStart;
      let key;
      const flat = (_c = this._singleLaneMeasurements) == null ? void 0 : _c.flat;
      if (this.options.lanes === 1 && flat != null) {
        key = this.options.getItemKey(index);
        itemStart = flat[index * 2] + startShift;
        cachedSize = flat[index * 2 + 1];
      } else {
        const item = this.measurementsCache[index];
        if (!item) return;
        key = item.key;
        itemStart = item.start + startShift;
        cachedSize = item.size;
      }
      const itemSize = this.itemSizeCache.get(key) ?? cachedSize;
      const delta = size - itemSize;
      if (delta !== 0) {
        const pendingTotalSize = endFromPending ? this.singleLaneTotalSize(pendingDelta) : void 0;
        const wasAtEnd = this.options.anchorTo === "end" && !isSmoothScroll(this.scrollState) && this.getVirtualDistanceFromEnd(pendingTotalSize) <= this.options.scrollEndThreshold;
        const prevTotalSize = wasAtEnd ? pendingTotalSize ?? this._getLayoutTotalSize() : 0;
        const nextTotalSize = wasAtEnd && endFromPending ? this.singleLaneTotalSize(pendingDelta + delta) : void 0;
        const scrollOffset = this.getScrollOffset();
        const isFirstMeasure = this._measuringRemount || !this.itemSizeCache.has(key);
        const defaultShouldAdjust = isFirstMeasure ? (
          // First measurement: compensate any item whose top sits above the
          // fold — the estimate→actual delta must be corrected regardless of
          // scroll direction, since the whole estimated block was above it.
          // The same holds for a remounted row: the cached size is all the
          // layout had for it while it was out of the range.
          itemStart < scrollOffset
        ) : (
          // Re-measurement: only compensate an item that is ENTIRELY above the
          // fold. An item that merely *spans* the fold (top above, bottom
          // below — e.g. a streaming chat message growing at its bottom)
          // changes size *below* the anchor point, so shifting scrollTop by the
          // delta would drag the viewport downward on every growth (#1218).
          // Also skip during backward scroll to avoid the "items jump while
          // scrolling up" cascade.
          itemStart + itemSize <= scrollOffset && this.scrollDirection !== "backward"
        );
        const shouldAdjustScroll = !isSmoothScroll(this.scrollState) && (this.shouldAdjustScrollPositionOnItemSizeChange !== void 0 ? this.shouldAdjustScrollPositionOnItemSizeChange(
          // The callback expects a VirtualItem; build one lazily only
          // when the consumer actually supplied a custom predicate. The
          // cached one is stale once an earlier entry of this batch
          // shifted it, or this row was resized since the last build.
          this.callbackItem(index, key, itemStart, itemSize),
          delta,
          this
        ) : defaultShouldAdjust);
        if (this.pendingMin === null || index < this.pendingMin) {
          this.pendingMin = index;
        }
        this.itemSizeCache.set(key, size);
        this.itemSizeCacheVersion++;
        this.pendingResizes.push({ index, delta, lane });
        let adjustedSync = false;
        if (!this._awaitingCommandReadBack()) {
          if (wasAtEnd) {
            adjustedSync = this.applyScrollAdjustment(
              (nextTotalSize ?? this._getLayoutTotalSize()) - prevTotalSize
            );
          } else if (shouldAdjustScroll) {
            adjustedSync = this.applyScrollAdjustment(delta);
          }
        }
        if (this._resizeBatch) {
          this._resizeBatch.notify = true;
          (_d = this._resizeBatch).sync || (_d.sync = adjustedSync);
          return;
        }
        this.notify(adjustedSync);
        this._noteClampMax();
        this._flushHoldIfReady(true);
        this._retryClampedAdjustment();
      } else if (!this.options.useCachedMeasurements) {
        if (!this.itemSizeCache.has(key)) this.itemSizeCache.set(key, size);
        const laneKey = this.laneKey(index, key);
        if (this.options.lanes > 1 && !this.laneAssignments.has(laneKey)) {
          const item = this.getMeasurements()[index];
          if (item) this.laneAssignments.set(laneKey, item.lane);
        }
      }
    };
    this.getVirtualItems = memo(
      () => [this.getVirtualIndexes(), this.getMeasurements(), this._holdOffset],
      (indexes, measurements, hold) => {
        const virtualItems = [];
        for (let k = 0, len = indexes.length; k < len; k++) {
          const i = indexes[k];
          const measurement = measurements[i];
          virtualItems.push(
            hold === 0 ? measurement : {
              ...measurement,
              start: measurement.start - hold,
              end: measurement.end - hold
            }
          );
        }
        return virtualItems;
      },
      {
        key: false,
        debug: () => this.options.debug
      }
    );
    this.getVirtualItemForOffset = (offset) => {
      var _a;
      const measurements = this.getMeasurements();
      if (measurements.length === 0) {
        return void 0;
      }
      const flat = (_a = this._singleLaneMeasurements) == null ? void 0 : _a.flat;
      const useFlat = this.options.lanes === 1 && flat != null;
      const idx = findNearestBinarySearch(
        0,
        measurements.length - 1,
        useFlat ? (i) => flat[i * 2] : (i) => notUndefined(measurements[i]).start,
        offset
      );
      return notUndefined(measurements[idx]);
    };
    this._noteClampMax = () => {
      if (!this._awaitingCommandReadBack()) return;
      const elementMax = this._elementMaxScrollOffset();
      if (elementMax === null) return;
      const write = this.pendingWrite;
      const max2 = Math.max(elementMax, 0) + this._holdOffset;
      if (max2 >= write.target) return;
      const lowMaxes = write.lowMaxes ?? (write.lowMaxes = []);
      if (lowMaxes[lowMaxes.length - 1] !== max2) lowMaxes.push(max2);
    };
    this.getMaxScrollOffset = () => (this._elementMaxScrollOffset() ?? 0) + this._holdOffset;
    this._toLayoutOffset = (elementOffset) => {
      var _a;
      let offset = elementOffset + this._holdOffset;
      if (((_a = this.pendingScrollAnchor) == null ? void 0 : _a.kind) === "anchor") {
        offset += this.pendingScrollAnchor.delta;
      }
      return offset;
    };
    this._readTrailing = (elementMax) => {
      if (elementMax === null) return;
      const trailing = elementMax + this.getSize() - this._drawnListEnd;
      this._trailing = trailing > 0 ? trailing : 0;
    };
    this._elementMaxScrollOffset = () => {
      const el = this.scrollElement;
      if (el === null) return null;
      if ("scrollHeight" in el) {
        return this.options.horizontal ? el.scrollWidth - el.clientWidth : el.scrollHeight - el.clientHeight;
      }
      if ("document" in el) {
        const doc = el.document.documentElement;
        return this.options.horizontal ? doc.scrollWidth - el.innerWidth : doc.scrollHeight - el.innerHeight;
      }
      return null;
    };
    this._momentumStop = null;
    this._stopMomentum = (done) => {
      const el = this.scrollElement;
      const win = this.targetWindow;
      if (el === null || win === null) return;
      const scroller = "document" in el ? el.document.scrollingElement : el;
      if (!(scroller == null ? void 0 : scroller.style)) return;
      if (this._momentumStop) {
        this._momentumStop.done = done;
        return;
      }
      const { style } = scroller;
      const property = this.options.horizontal ? "overflow-x" : "overflow-y";
      const value = style.getPropertyValue(property);
      const priority = style.getPropertyPriority(property);
      const crossSize = () => this.options.horizontal ? scroller.clientHeight : scroller.clientWidth;
      const crossSizeBefore = crossSize();
      style.setProperty(property, "hidden", "important");
      if (crossSize() !== crossSizeBefore) {
        style.setProperty(property, value, priority);
        return;
      }
      const stop = {
        // False when the app replaced the hidden value: the fling may not
        // have stopped.
        restore: () => {
          if (style.getPropertyValue(property) !== "hidden" || style.getPropertyPriority(property) !== "important") {
            return false;
          }
          style.setProperty(property, value, priority);
          return true;
        },
        done
      };
      this._momentumStop = stop;
      win.requestAnimationFrame(
        () => win.requestAnimationFrame(() => {
          if (this._momentumStop !== stop) return;
          this._momentumStop = null;
          if (stop.restore()) stop.done();
        })
      );
    };
    this._isUnscrollable = () => {
      const layoutMax = this._getLayoutTotalSize() + this.options.scrollMargin - this.getSize();
      if (layoutMax > 0) return false;
      if (this._drawnListEnd !== Math.max(this._getLayoutTotalSize() - this._holdOffset, 0) + this.options.scrollMargin) {
        return false;
      }
      const elementMax = this._elementMaxScrollOffset();
      return elementMax !== null && elementMax <= 0.5;
    };
    this._clampedBy = (target) => {
      const elementMax = this._elementMaxScrollOffset();
      if (elementMax === null) return null;
      const maxAtWrite = elementMax + this._holdOffset;
      return target > maxAtWrite + 0.5 ? { target, maxAtWrite } : null;
    };
    this.getVirtualDistanceFromEnd = (totalSize = this._getLayoutTotalSize()) => {
      return Math.max(
        totalSize + this.options.scrollMargin - this.getSize() - this.getScrollOffset(),
        0
      );
    };
    this.getDistanceFromEnd = () => {
      return Math.max(this.getMaxScrollOffset() - this.getScrollOffset(), 0);
    };
    this.isAtEnd = (threshold = this.options.scrollEndThreshold) => {
      return this.getDistanceFromEnd() <= threshold;
    };
    this._getAlignedOffset = (toOffset, align, itemSize = 0) => {
      const size = this.getSize();
      if (align === "auto") {
        align = toOffset >= this.getScrollOffset() + size ? "end" : "start";
      }
      if (align === "center") {
        toOffset += (itemSize - size) / 2;
      } else if (align === "end") {
        toOffset -= size;
      }
      const maxOffset = this.getMaxScrollOffset();
      return {
        offset: Math.max(Math.min(maxOffset, toOffset), 0),
        natural: toOffset
      };
    };
    this.getOffsetForAlignment = (toOffset, align, itemSize = 0) => {
      if (!this.scrollElement) return 0;
      return this._getAlignedOffset(toOffset, align, itemSize).offset;
    };
    this.getOffsetForIndex = (index, align = "auto") => {
      const target = this._getOffsetForIndex(index, align);
      return target ? [target.offset, target.align] : void 0;
    };
    this._isShortOfLayout = (target, offset) => {
      if (target.index == null || target.toEnd) return false;
      if (this._elementMaxScrollOffset() === null) return false;
      const info = this._getOffsetForIndex(
        target.index,
        target.align,
        target.autoEdge
      );
      if (info === void 0) return false;
      const layoutMax = Math.max(
        this._getLayoutTotalSize() + this.options.scrollMargin - this.getSize(),
        0
      );
      return offset < Math.min(info.natural, layoutMax) - 1;
    };
    this.scrollToOffset = (toOffset, {
      align = "start",
      behavior = "auto",
      onSettled
    } = {}) => {
      this._startScroll(
        { index: null, align },
        this.getOffsetForAlignment(toOffset, align),
        behavior,
        "absolute",
        onSettled
      );
    };
    this.scrollToIndex = (index, {
      align: initialAlign = "auto",
      behavior = "auto",
      onSettled
    } = {}) => {
      index = Math.max(0, Math.min(index, this.options.count - 1));
      const offsetInfo = this.getOffsetForIndex(index, initialAlign);
      if (!offsetInfo) {
        if (onSettled) queueMicrotask(() => onSettled(false));
        return;
      }
      const [offset] = offsetInfo;
      const autoEdge = initialAlign === "auto" ? this.getAutoEdge(index) : void 0;
      this._startScroll(
        { index, align: initialAlign, autoEdge },
        offset,
        behavior,
        "absolute",
        onSettled
      );
    };
    this.scrollBy = (delta, { behavior = "auto", onSettled } = {}) => {
      const offset = this.getOffsetForAlignment(
        (this.getCommandWrittenOffset() ?? this.getScrollOffset()) + delta,
        "start"
      );
      this._startScroll(
        { index: null, align: "start" },
        offset,
        behavior,
        "relative",
        onSettled
      );
    };
    this.scrollToEnd = ({ behavior = "auto", onSettled } = {}) => {
      if (this.options.count > 0) {
        this._startScroll(
          { index: this.options.count - 1, align: "end", toEnd: true },
          Math.max(this.getMaxScrollOffset(), 0),
          behavior,
          "absolute",
          onSettled
        );
        return;
      }
      this._startScroll(
        { index: null, align: "start", toEnd: true },
        this.getOffsetForAlignment(
          Math.max(this.getTotalSize() - this.getSize(), 0),
          "start"
        ),
        behavior,
        "absolute",
        onSettled
      );
    };
    this.cancelScroll = () => {
      if (this.rafId != null && this.targetWindow) {
        this.targetWindow.cancelAnimationFrame(this.rafId);
        this.rafId = null;
      }
      this.scrollState = null;
    };
    this.getTotalSize = () => {
      const total = Math.max(this._getLayoutTotalSize() - this._holdOffset, 0);
      this._drawnListEnd = total + this.options.scrollMargin;
      return total;
    };
    this.pendingItemForOffset = (offset) => {
      const { flat, items } = this._singleLaneMeasurements;
      const start = (index2) => {
        let shifted = flat[index2 * 2];
        for (const resize of this.pendingResizes) {
          if (resize.index < index2) shifted += resize.delta;
        }
        return shifted;
      };
      let index = findNearestBinarySearch(
        0,
        this.options.count - 1,
        start,
        offset
      );
      while (index + 1 < this.options.count && start(index + 1) === start(index)) {
        index++;
      }
      return {
        key: getMeasurementKey(items[index]),
        start: start(index),
        index
      };
    };
    this.singleLaneTotalSize = (pendingDelta) => {
      const flat = this._singleLaneMeasurements.flat;
      const last = this.options.count - 1;
      return Math.max(
        flat[last * 2] + flat[last * 2 + 1] + pendingDelta - this.options.scrollMargin + this.options.paddingEnd,
        0
      );
    };
    this._getLayoutTotalSize = () => {
      var _a, _b;
      const measurements = this.getMeasurements();
      let end;
      if (measurements.length === 0) {
        end = this.options.scrollMargin + this.options.paddingStart;
      } else if (this.options.lanes === 1) {
        const lastIdx = measurements.length - 1;
        const flat = (_a = this._singleLaneMeasurements) == null ? void 0 : _a.flat;
        if (flat != null) {
          end = flat[lastIdx * 2] + flat[lastIdx * 2 + 1];
        } else {
          end = ((_b = measurements[lastIdx]) == null ? void 0 : _b.end) ?? 0;
        }
      } else {
        end = -Infinity;
        for (const index of this.laneLastIndex) {
          if (index !== void 0) end = Math.max(end, measurements[index].end);
        }
      }
      return Math.max(
        end - this.options.scrollMargin + this.options.paddingEnd,
        0
      );
    };
    this.takeSnapshot = () => {
      var _a;
      const snapshot = [];
      if (this.itemSizeCache.size === 0) return snapshot;
      const m = this.getMeasurements();
      const lazyItems = this.options.lanes === 1 ? (_a = this._singleLaneMeasurements) == null ? void 0 : _a.items : null;
      for (let i = 0; i < m.length; i++) {
        const key = lazyItems ? getMeasurementKey(lazyItems[i]) : m[i].key;
        if (this.itemSizeCache.has(key)) {
          const item = m[i];
          snapshot.push({
            index: item.index,
            key: item.key,
            start: item.start,
            size: item.size,
            end: item.end,
            lane: item.lane
          });
        }
      }
      return snapshot;
    };
    this._scrollToOffset = (offset, {
      adjustments,
      behavior
    } = {}) => {
      const write = {
        target: offset + (adjustments ?? 0),
        smooth: behavior === "smooth"
      };
      this.pendingWrite = write;
      this.options.scrollToFn(
        offset - this._holdOffset,
        { behavior, adjustments },
        this
      );
      const seen = this._readElementOffset();
      if (seen !== null) this._lastSeenOffset = seen;
      return write;
    };
    this.getCommandWrittenOffset = () => this.scrollState !== null && this.pendingWrite !== null && !this.pendingWrite.smooth ? this.pendingWrite.target : null;
    this._awaitingCommandReadBack = () => {
      const writtenOffset = this.getCommandWrittenOffset();
      return !(isIOSWebKit() && this._iosGesture.dragging()) && writtenOffset !== null && !approxEqual(writtenOffset, this.getScrollOffset());
    };
    this._followOffsetTarget = (delta) => {
      if (this.scrollState !== null && this.scrollState.index == null) {
        this.scrollState.lastTargetOffset += delta;
      }
    };
    this._landedBeforeAnchor = (state, delta) => state.phase !== "queued" && (state.stableFrames > 0 || approxEqual(this.getScrollOffset() - delta, state.lastTargetOffset));
    this._followAnchor = (delta) => {
      this._followOffsetTarget(delta);
      const state = this.scrollState;
      if ((state == null ? void 0 : state.index) != null && !state.toEnd && this._landedBeforeAnchor(state, delta)) {
        state.reached = !state.targetClamped;
        this.scrollState = null;
      }
    };
    this.measure = ({ keepMeasured = false } = {}) => {
      this.pendingMin = null;
      if (!keepMeasured) {
        this.itemSizeCache.clear();
        this.laneAssignments.clear();
      }
      this.itemSizeCacheVersion++;
      this.notify(false);
    };
    this.setOptions(opts);
  }
  // The in-flight command. Assigning here is the one way a command ends,
  // whichever code path ends it, so its `onSettled` is called from the setter. A
  // microtask keeps it out of the operation that ended the command, which
  // may still be updating the position or about to notify.
  get scrollState() {
    return this._scrollState;
  }
  set scrollState(next) {
    const prev = this._scrollState;
    this._scrollState = next;
    if ((prev == null ? void 0 : prev.phase) === "smooth" && (next == null ? void 0 : next.phase) !== "smooth") {
      this.remeasureMountedRows();
    }
    if (prev !== null && prev !== next && prev.onSettled) {
      const { onSettled, reached = false } = prev;
      queueMicrotask(() => onSettled(reached));
    }
  }
  /**
   * @deprecated Always 0: a scroll correction is folded into `scrollOffset`
   * at once, so there is never an outstanding adjustment to add to it. Read
   * `scrollOffset` alone.
   */
  get scrollAdjustments() {
    return 0;
  }
  // Returns `true` when it performed a synchronous `scrollTop` write this
  // tick, `false` when the delta was zero or the write was deferred (iOS).
  // `resizeItem` uses that to decide whether the follow-up `notify` must be
  // synchronous so the grown transforms commit in the same paint (#1227).
  applyScrollAdjustment(delta, behavior) {
    if (delta === 0) return false;
    this._followOffsetTarget(delta);
    if (!this._canWriteScroll()) {
      this._holdOffset += delta;
      if (this.scrollOffset !== null) this.scrollOffset += delta;
      return true;
    } else {
      const offset = this.getScrollOffset();
      this._clampedAdjustment = this._clampedBy(offset + delta);
      const write = this._scrollToOffset(offset, {
        adjustments: delta,
        behavior
      });
      if (write.target < 0) write.target = 0;
      const state = this.scrollState;
      if (state !== null && state.index == null && state.lastTargetOffset < 0) {
        state.lastTargetOffset = 0;
      }
      if (this.scrollOffset !== null) {
        if (this.pendingWrite === write) this.scrollOffset += delta;
        if (this.scrollOffset < 0) this.scrollOffset = 0;
      }
      return true;
    }
  }
  scheduleScrollReconcile() {
    if (!this.targetWindow) {
      this.scrollState = null;
      return;
    }
    if (this.rafId != null) return;
    this.rafId = this.targetWindow.requestAnimationFrame(() => {
      this.rafId = null;
      this.reconcileScroll();
    });
  }
  getScrollStateTarget(state) {
    var _a;
    if (state.index == null) return state.lastTargetOffset;
    if (state.toEnd) return Math.max(this.getMaxScrollOffset(), 0);
    return ((_a = this._getOffsetForIndex(state.index, state.align, state.autoEdge)) == null ? void 0 : _a.offset) ?? state.lastTargetOffset;
  }
  reconcileScroll() {
    if (!this.scrollState) return;
    const el = this.scrollElement;
    if (!el) return;
    if (this.options.count === 0 && this.scrollState.index != null && !this.scrollState.toEnd) {
      this.scrollState = null;
      return;
    }
    const MAX_RECONCILE_MS = 5e3;
    if (this.now() - this.scrollState.startedAt > MAX_RECONCILE_MS) {
      this.scrollState = null;
      return;
    }
    if (this.scrollState.phase === "queued") {
      this.scheduleScrollReconcile();
      return;
    }
    if (this.scrollState.toEnd && this.scrollState.index == null && this.options.count > 0) {
      this.scrollState.index = this.options.count - 1;
      this.scrollState.align = "end";
    }
    this.getMeasurements();
    const targetOffset = this.getScrollStateTarget(this.scrollState);
    const STABLE_FRAMES = this.scrollState.index == null ? 1 : this.options.useAnimationFrameWithResizeObserver ? 3 : 2;
    const targetChanged = targetOffset !== this.scrollState.lastTargetOffset;
    if (!targetChanged && approxEqual(targetOffset, this.getScrollOffset())) {
      if (this.scrollState.phase === "smooth") {
        this.scrollState.phase = "smoothLanded";
        this.remeasureMountedRows();
      } else if (this.scrollState.phase === "smoothFinishing") {
        this.scrollState.phase = "instant";
      }
      this.scrollState.stableFrames++;
      if (this.scrollState.stableFrames >= STABLE_FRAMES) {
        const state = this.scrollState;
        state.reached = true;
        if (this.getScrollOffset() !== targetOffset) {
          this._scrollToOffset(targetOffset, { behavior: "auto" });
        }
        if (this.scrollState === state) this.scrollState = null;
        return;
      }
    } else {
      this.scrollState.stableFrames = 0;
      if (targetChanged) {
        const viewport = this.getSize() || 600;
        const distance = Math.abs(targetOffset - this.getScrollOffset());
        const keepSmooth = isSmoothScroll(this.scrollState) && distance > viewport;
        this.scrollState.lastTargetOffset = targetOffset;
        this.scrollState.targetClamped = this._isShortOfLayout(
          this.scrollState,
          targetOffset
        );
        if (keepSmooth) {
          this.scrollState.phase = "smooth";
        } else if (this.scrollState.phase === "smooth") {
          this.scrollState.phase = "smoothFinishing";
          this.remeasureMountedRows();
        } else if (this.scrollState.phase === "smoothLanded") {
          this.scrollState.phase = "instant";
        }
        this._clampedAdjustment = null;
        this._scrollToOffset(targetOffset, {
          behavior: keepSmooth ? "smooth" : "auto"
        });
      } else if (
        // A correction moved the element and not the target: a row in
        // another lane, or deltas that cancel out at the target. Nothing
        // else would bring the element back.
        this.scrollState.index != null && this.scrollState.phase === "instant" && this.pendingWrite === null && this._canWriteScroll()
      ) {
        this._clampedAdjustment = null;
        this._scrollToOffset(targetOffset, { behavior: "auto" });
      }
    }
    this.scheduleScrollReconcile();
  }
  // The edge of the viewport an item is past, which is the edge `auto`
  // brings it to. None for an item in view, or one that fills the viewport.
  getAutoEdge(index) {
    const item = this.getMeasurements()[Math.max(0, Math.min(index, this.options.count - 1))];
    if (!item) return;
    const size = this.getSize();
    const scrollOffset = this.getScrollOffset();
    const viewStart = scrollOffset + this.options.scrollPaddingStart;
    const viewEnd = scrollOffset + size - this.options.scrollPaddingEnd;
    const isLarger = size > 0 && item.size > viewEnd - viewStart;
    if (isLarger && item.start <= viewStart && item.end >= viewEnd) return;
    if (item.end >= viewEnd) return "end";
    if (item.start <= viewStart) return "start";
    return;
  }
  // `autoEdge`: the edge an in-flight `auto` command brings the item to (see
  // `ScrollState`), in place of the one the current position gives. `natural`
  // is the alignment target before the sizer clamps it.
  _getOffsetForIndex(index, align, autoEdge = align === "auto" ? this.getAutoEdge(index) : void 0) {
    index = Math.max(0, Math.min(index, this.options.count - 1));
    const size = this.getSize();
    const scrollOffset = this.getScrollOffset();
    const item = this.getMeasurements()[index];
    if (!item) return;
    if (align === "auto") {
      if (autoEdge === void 0) {
        return { offset: scrollOffset, align, natural: scrollOffset };
      }
      const fits = size <= 0 || item.size <= size - this.options.scrollPaddingStart - this.options.scrollPaddingEnd;
      align = autoEdge === "end" && fits ? "end" : "start";
    }
    if (align === "end" && index === this.options.count - 1) {
      const maxOffset = this.getMaxScrollOffset();
      const {
        lanes,
        paddingEnd,
        scrollMargin,
        scrollPaddingStart: scrollPaddingStart2,
        scrollPaddingEnd: scrollPaddingEnd2
      } = this.options;
      const ownEnd = item.end + scrollPaddingEnd2 - size;
      let toOffset2 = maxOffset - paddingEnd + scrollPaddingEnd2;
      if (lanes > 1 && Math.min(toOffset2, maxOffset) + scrollPaddingStart2 > item.start) {
        const tallestEnd = this._getLayoutTotalSize() + scrollMargin - paddingEnd;
        toOffset2 = Math.max(toOffset2 - (tallestEnd - item.end), ownEnd);
      }
      toOffset2 = Math.min(toOffset2, maxOffset);
      if (toOffset2 + scrollPaddingStart2 >= item.end) toOffset2 = ownEnd;
      return {
        offset: Math.max(Math.min(toOffset2, maxOffset), 0),
        align,
        natural: ownEnd
      };
    }
    const { scrollPaddingStart, scrollPaddingEnd } = this.options;
    const freeSize = Math.max(size - scrollPaddingStart - scrollPaddingEnd, 0);
    const toOffset = align === "end" ? item.end + scrollPaddingEnd : align === "center" ? item.start - scrollPaddingStart + (size - freeSize) / 2 : item.start - scrollPaddingStart;
    if (!this.scrollElement) return { offset: 0, align, natural: 0 };
    return {
      ...this._getAlignedOffset(toOffset, align, item.size),
      align
    };
  }
  // Every scroll command starts here: it becomes the in-flight command,
  // writes its first target and leaves reconcile to retarget and retire it.
  //
  // Targets are layout offsets. A correction held for the wheel is written
  // before the command (below). One held for a touch or a bounce is not
  // dropped by a command: the write lands the element `_holdOffset` short
  // of the target, under the rows exposed shifted by the same amount, and
  // the flush moves both together once a write is possible. Unless the
  // target is less than the hold (below).
  //
  // An index or end target that is already at its offset starts a smooth
  // scroll as landed; an offset target never does, so its first scroll
  // event is read as the user's (see the scroll handler in `_willUpdate`).
  _startScroll(target, offset, behavior, kind, onSettled) {
    if (this._wheelTimer !== null && this.targetWindow) {
      this.targetWindow.clearTimeout(this._wheelTimer);
      this._wheelTimer = null;
      this.scrollState = null;
      this._flushHoldIfReady(true);
    }
    this.pendingScrollAnchor = null;
    this._clampedAdjustment = null;
    const tail = this._iosGesture.tail();
    if (kind === "absolute" && tail !== null) {
      if (tail === "fling" && momentumOverridesWrites()) {
        this._stopMomentum(() => {
          const state = this.scrollState;
          if ((state == null ? void 0 : state.phase) !== "queued" || // A finger came down: it owns the scroll until it lifts.
          this._iosGesture.tail() !== "fling" || // In a bounce WebKit can drop the write (#1287): the tail
          // decides, as without the stop. (Not `flingCaught`: our stop
          // also ends the fling at speed, so a slow frame would read as
          // a catch and the tail would drop the command.)
          this._reportedOverscroll) {
            return;
          }
          this._iosGesture.end();
          this._flushHoldIfReady(true);
          this._writeAwaitingCommand();
        });
        this.scrollState = {
          ...target,
          startedAt: this.now(),
          lastTargetOffset: offset,
          targetClamped: this._isShortOfLayout(target, offset),
          stableFrames: 0,
          phase: "queued",
          behavior,
          samples: [],
          onSettled
        };
        this.scheduleScrollReconcile();
        return;
      }
      this._iosGesture.end();
    }
    if (offset < this._holdOffset && this._canWriteScroll()) {
      this.scrollState = null;
      this._flushHoldIfReady(true);
      this._clampedAdjustment = null;
      offset = Math.min(offset, Math.max(this.getMaxScrollOffset(), 0));
    }
    this.scrollState = {
      ...target,
      startedAt: this.now(),
      lastTargetOffset: offset,
      targetClamped: this._isShortOfLayout(target, offset),
      stableFrames: 0,
      behavior,
      phase: initialScrollPhase(
        behavior,
        target.index != null && approxEqual(offset, this.getScrollOffset())
      ),
      onSettled
    };
    this._scrollToOffset(offset, { behavior });
    this.scheduleScrollReconcile();
  }
}
const findNearestBinarySearch = (low, high, getCurrentValue, value) => {
  while (low <= high) {
    const middle = (low + high) / 2 | 0;
    const currentValue = getCurrentValue(middle);
    if (currentValue < value) {
      low = middle + 1;
    } else if (currentValue > value) {
      high = middle - 1;
    } else {
      return middle;
    }
  }
  if (low > 0) {
    return low - 1;
  } else {
    return 0;
  }
};
function findNearestBinarySearchFlat(flat, high, value) {
  let low = 0;
  while (low <= high) {
    const middle = (low + high) / 2 | 0;
    const currentValue = flat[middle * 2];
    if (currentValue < value) {
      low = middle + 1;
    } else if (currentValue > value) {
      high = middle - 1;
    } else {
      return middle;
    }
  }
  return low > 0 ? low - 1 : 0;
}
function calculateRangeImpl(measurements, outerSize, scrollOffset, lanes, flat, laneLastIndex) {
  const lastIndex = measurements.length - 1;
  if (measurements.length <= lanes) {
    return { startIndex: 0, endIndex: lastIndex };
  }
  if (lanes === 1 && flat !== null) {
    const startIndex2 = findNearestBinarySearchFlat(
      flat,
      lastIndex,
      scrollOffset
    );
    let endIndex2 = startIndex2;
    const limit = scrollOffset + outerSize;
    while (endIndex2 < lastIndex && flat[endIndex2 * 2] + flat[endIndex2 * 2 + 1] < limit) {
      endIndex2++;
    }
    return { startIndex: startIndex2, endIndex: endIndex2 };
  }
  const getStart = (index) => measurements[index].start;
  let startIndex = findNearestBinarySearch(0, lastIndex, getStart, scrollOffset);
  let endIndex = startIndex;
  if (lanes === 1) {
    while (endIndex < lastIndex && measurements[endIndex].end < scrollOffset + outerSize) {
      endIndex++;
    }
  } else if (lanes > 1) {
    const endPerLane = Array(lanes).fill(0);
    while (endIndex < lastIndex && endPerLane.some(
      (pos, lane) => pos < scrollOffset + outerSize && (laneLastIndex[lane] ?? -1) >= endIndex
    )) {
      const item = measurements[endIndex];
      endPerLane[item.lane] = item.end;
      endIndex++;
    }
    const startPerLane = Array(lanes).fill(scrollOffset + outerSize);
    while (startIndex >= 0 && startPerLane.some((pos) => pos >= scrollOffset)) {
      const item = measurements[startIndex];
      startPerLane[item.lane] = item.start;
      startIndex--;
    }
    startIndex = Math.max(0, startIndex - startIndex % lanes);
    endIndex = Math.min(lastIndex, endIndex + (lanes - 1 - endIndex % lanes));
  }
  return { startIndex, endIndex };
}
const useIsomorphicLayoutEffect = typeof document !== "undefined" ? React.useLayoutEffect : React.useEffect;
function useVirtualizerBase({
  useFlushSync = true,
  directDomUpdates = false,
  directDomUpdatesMode = "transform",
  ...options
}) {
  const [, dispatch] = React.useReducer((x) => x + 1, 0);
  const rerender = React.useRef(dispatch).current;
  const directRef = React.useRef({
    enabled: directDomUpdates,
    mode: directDomUpdatesMode,
    container: null,
    lastSize: null,
    // Keyed by the element itself so a remounted node (same key, new DOM
    // node — e.g. when `enabled` is toggled off then on) is treated as fresh
    // and gets its style written.
    lastPositions: /* @__PURE__ */ new WeakMap(),
    // The range and `isScrolling` of the last render.
    renderedRange: null
  });
  directRef.current.enabled = directDomUpdates;
  directRef.current.mode = directDomUpdatesMode;
  const measuringFromRef = React.useRef(false);
  const applyContainerSize = (instance2) => {
    const state = directRef.current;
    if (!state.enabled || !state.container) return;
    const totalSize = instance2.getTotalSize();
    if (totalSize !== state.lastSize) {
      state.lastSize = totalSize;
      const sizeAxis = instance2.options.horizontal ? "width" : "height";
      state.container.style[sizeAxis] = `${totalSize}px`;
    }
  };
  const applyItemPosition = (instance2, item, el) => {
    const state = directRef.current;
    const horizontal = !!instance2.options.horizontal;
    const next = item.start - instance2.options.scrollMargin;
    if (state.lastPositions.get(el) === next) return;
    state.lastPositions.set(el, next);
    if (state.mode === "transform") {
      el.style.transform = horizontal ? `translate3d(${next}px, 0, 0)` : `translate3d(0, ${next}px, 0)`;
    } else {
      el.style[horizontal ? "left" : "top"] = `${next}px`;
    }
  };
  const applyDirectStyles = (instance2) => {
    const state = directRef.current;
    if (!state.enabled || !state.container) return;
    applyContainerSize(instance2);
    for (const item of instance2.getVirtualItems()) {
      const el = instance2.elementsCache.get(item.key);
      if (el) applyItemPosition(instance2, item, el);
    }
  };
  const resolvedOptions = {
    ...options,
    onChange: (instance2, sync) => {
      var _a;
      const state = directRef.current;
      let shouldRerender = true;
      if (state.enabled) {
        applyDirectStyles(instance2);
        const range = instance2.range;
        const rendered = state.renderedRange;
        shouldRerender = !rendered || rendered.isScrolling !== instance2.isScrolling || rendered.startIndex !== (range == null ? void 0 : range.startIndex) || rendered.endIndex !== (range == null ? void 0 : range.endIndex);
      }
      if (shouldRerender) {
        if (useFlushSync && sync && !measuringFromRef.current) {
          flushSync(rerender);
        } else {
          rerender();
        }
      }
      (_a = options.onChange) == null ? void 0 : _a.call(options, instance2, sync);
    }
  };
  const [instance] = React.useState(() => {
    const v = new Virtualizer(
      resolvedOptions
    );
    const measureElement2 = v.measureElement;
    v.measureElement = (node) => {
      measuringFromRef.current = true;
      try {
        measureElement2(node);
      } finally {
        measuringFromRef.current = false;
      }
      const state = directRef.current;
      if (node !== null && state.enabled && state.container) {
        const index = v.indexFromElement(node);
        const item = v.getVirtualItems().find((row) => row.index === index) ?? v.measurementsCache[index];
        if (item) applyItemPosition(v, item, node);
      }
    };
    return Object.assign(v, {
      containerRef: (node) => {
        const state = directRef.current;
        state.container = node;
        state.lastSize = null;
        if (node !== null) {
          applyDirectStyles(v);
        }
      }
    });
  });
  instance.setOptions(resolvedOptions);
  if (directDomUpdates) {
    const range = instance.calculateRange();
    directRef.current.renderedRange = range && {
      startIndex: range.startIndex,
      endIndex: range.endIndex,
      isScrolling: instance.isScrolling
    };
  }
  useIsomorphicLayoutEffect(() => {
    return instance._didMount();
  }, []);
  useIsomorphicLayoutEffect(() => {
    applyContainerSize(instance);
    return instance._willUpdate();
  });
  useIsomorphicLayoutEffect(() => {
    applyDirectStyles(instance);
  });
  return instance;
}
function useVirtualizer(options) {
  return useVirtualizerBase({
    observeElementRect,
    observeElementOffset,
    scrollToFn: elementScroll,
    ...options
  });
}
function resolveColumnValue(column, row) {
  const raw = typeof column.value === "function" ? column.value(row) : row[column.value];
  if (raw == null) return null;
  if (raw instanceof Date) return raw;
  if (typeof raw === "string" || typeof raw === "number" || typeof raw === "boolean") {
    return raw;
  }
  return String(raw);
}
function formatColumnValue(value) {
  if (value == null) return "";
  if (value instanceof Date) {
    return Number.isNaN(value.getTime()) ? "" : value.toISOString();
  }
  return String(value);
}
function compareColumnValues(a, b) {
  const left = a instanceof Date ? a.getTime() : a;
  const right = b instanceof Date ? b.getTime() : b;
  if (left == null && right == null) return 0;
  if (left == null) return -1;
  if (right == null) return 1;
  if (typeof left === "number" && typeof right === "number") return left - right;
  if (typeof left === "boolean" && typeof right === "boolean") {
    return Number(left) - Number(right);
  }
  return String(left).localeCompare(String(right), void 0, { numeric: true });
}
function csvNeutralize(value) {
  if (value !== "" && /^[=+\-@\t\r]/.test(value)) {
    return `'${value}`;
  }
  return value;
}
function csvEscape(value) {
  const neutralized = csvNeutralize(value);
  if (/[",\n\r]/.test(neutralized)) {
    return `"${neutralized.replace(/"/g, '""')}"`;
  }
  return neutralized;
}
function cellCsvValue(column, row) {
  return formatColumnValue(resolveColumnValue(column, row));
}
function buildCsv(columns, rows) {
  const header = columns.map((col) => csvEscape(col.header)).join(",");
  const lines = rows.map(
    (row) => columns.map((col) => csvEscape(cellCsvValue(col, row))).join(",")
  );
  return [header, ...lines].join("\n") + (rows.length ? "\n" : "\n");
}
function downloadCsv(filename, csv) {
  const blob = new Blob([csv], { type: "text/csv;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  a.click();
  URL.revokeObjectURL(url);
}
async function downloadCsvUrl(url, filename) {
  const res = await fetch(url, { credentials: "same-origin" });
  if (!res.ok) {
    throw new Error(`CSV export failed (${res.status})`);
  }
  const blob = await res.blob();
  const href = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = href;
  a.download = filename;
  a.click();
  URL.revokeObjectURL(href);
}
const DEFAULT_DATE_PRESETS = [
  { id: "5m", label: "Last 5m", ms: 5 * 60 * 1e3 },
  { id: "15m", label: "Last 15m", ms: 15 * 60 * 1e3 },
  { id: "1h", label: "Last 1h", ms: 60 * 60 * 1e3 },
  { id: "24h", label: "Last 24h", ms: 24 * 60 * 60 * 1e3 },
  { id: "7d", label: "Last 7d", ms: 7 * 24 * 60 * 60 * 1e3 },
  { id: "all", label: "All" }
];
const RANGE_OPTION = "__range__";
function isDateFilter(column) {
  return typeof column.filter === "object" && column.filter.type === "date";
}
function resolveDateFilter(filter) {
  var _a;
  return {
    presets: ((_a = filter == null ? void 0 : filter.presets) == null ? void 0 : _a.length) ? filter.presets : DEFAULT_DATE_PRESETS,
    range: (filter == null ? void 0 : filter.range) !== false,
    defaultValue: (filter == null ? void 0 : filter.default) ?? ""
  };
}
function filterDefault(column) {
  if (!column.filter || typeof column.filter === "string") return "";
  return column.filter.default ?? "";
}
function defaultFilterMap(columns) {
  const out = {};
  for (const column of columns) {
    const value = filterDefault(column);
    if (value) out[column.id] = value;
  }
  return out;
}
function isRangeValue(value) {
  return value.startsWith("range:");
}
function encodeRange(start, end) {
  return `range:${start}/${end}`;
}
function decodeRange(value) {
  if (!isRangeValue(value)) return null;
  const body = value.slice("range:".length);
  const split = body.indexOf("/");
  if (split < 0) return null;
  return { start: body.slice(0, split), end: body.slice(split + 1) };
}
function parseLocal(value) {
  if (!value) return null;
  const parsed = new Date(value);
  return Number.isNaN(parsed.getTime()) ? null : parsed;
}
function dateFilterBounds(value, spec, now) {
  const current = value || spec.defaultValue;
  if (!current || current === "all") return {};
  const range = decodeRange(current);
  if (range) {
    const since = range.start ? parseLocal(range.start) : null;
    const until = range.end ? parseLocal(range.end) : null;
    if (range.start && !since) return { error: "Invalid start time" };
    if (range.end && !until) return { error: "Invalid end time" };
    if (since && until && since.getTime() > until.getTime()) {
      return { error: "Start time must be before or equal to end time" };
    }
    return { since: since ?? void 0, until: until ?? void 0 };
  }
  const preset = spec.presets.find((item) => item.id === current);
  if (!preset || preset.id === "all" || !preset.ms) return {};
  return { since: new Date(now.getTime() - preset.ms) };
}
function dateFilterQuery(value, spec, now) {
  var _a, _b;
  const bounds = dateFilterBounds(value, spec, now);
  return {
    since: (_a = bounds.since) == null ? void 0 : _a.toISOString(),
    until: (_b = bounds.until) == null ? void 0 : _b.toISOString()
  };
}
function cellDate(value) {
  if (value instanceof Date) return Number.isNaN(value.getTime()) ? null : value;
  if (typeof value === "string" || typeof value === "number") {
    const parsed = new Date(value);
    return Number.isNaN(parsed.getTime()) ? null : parsed;
  }
  return null;
}
function dateFilterMatches(cell, value, spec, now) {
  const bounds = dateFilterBounds(value, spec, now);
  if (bounds.error) return false;
  if (!bounds.since && !bounds.until) return true;
  const date = cellDate(cell);
  if (!date) return false;
  if (bounds.since && date.getTime() < bounds.since.getTime()) return false;
  if (bounds.until && date.getTime() > bounds.until.getTime()) return false;
  return true;
}
function formatStamp(value) {
  const date = parseLocal(value);
  if (!date) return value;
  const months = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
  const hh = String(date.getHours()).padStart(2, "0");
  const mm = String(date.getMinutes()).padStart(2, "0");
  return `${months[date.getMonth()]} ${date.getDate()} ${hh}:${mm}`;
}
function formatRangeLabel(value) {
  const range = decodeRange(value);
  if (!range) return value;
  const start = range.start ? formatStamp(range.start) : "";
  const end = range.end ? formatStamp(range.end) : "";
  if (start && end) {
    const startDate = parseLocal(range.start);
    const endDate = parseLocal(range.end);
    if (startDate && endDate && startDate.getFullYear() === endDate.getFullYear() && startDate.getMonth() === endDate.getMonth() && startDate.getDate() === endDate.getDate()) {
      const hh = String(endDate.getHours()).padStart(2, "0");
      const mm = String(endDate.getMinutes()).padStart(2, "0");
      return `${start} – ${hh}:${mm}`;
    }
    return `${start} – ${end}`;
  }
  return start || end || "Range";
}
function dateFilterLabel(value, spec) {
  var _a;
  const current = value || spec.defaultValue;
  if (isRangeValue(current)) return formatRangeLabel(current);
  return ((_a = spec.presets.find((item) => item.id === current)) == null ? void 0 : _a.label) ?? current;
}
function dateFilterIsActive(value, spec) {
  const current = value || spec.defaultValue;
  return Boolean(current) && current !== "all";
}
function activeDateColumn(columns) {
  return columns.find((column) => isDateFilter(column));
}
const OVERLAY_ATTR = "data-gatedock-overlay";
function parentElementOrHost(node) {
  if (node instanceof Element && node.parentElement) return node.parentElement;
  const root = node.getRootNode();
  if (root instanceof ShadowRoot && root.host instanceof HTMLElement) return root.host;
  return null;
}
function createsFixedContainingBlock(style) {
  if (style.transform && style.transform !== "none") return true;
  if (style.perspective && style.perspective !== "none") return true;
  if (style.filter && style.filter !== "none") return true;
  if (style.backdropFilter && style.backdropFilter !== "none") return true;
  if (style.translate && style.translate !== "none") return true;
  if (style.rotate && style.rotate !== "none") return true;
  if (style.scale && style.scale !== "none") return true;
  const contain = style.contain || "";
  if (/\b(paint|layout|strict|content)\b/.test(contain)) return true;
  const willChange = style.willChange || "";
  return /\b(transform|perspective|filter|contain)\b/.test(willChange);
}
function fixedContainingBlock(from) {
  let node = parentElementOrHost(from);
  while (node) {
    if (createsFixedContainingBlock(getComputedStyle(node))) return node;
    node = parentElementOrHost(node);
  }
  return null;
}
function fixedPositionForViewportPoint(from, viewportX, viewportY) {
  const block = fixedContainingBlock(from);
  if (!block) return { top: viewportY, left: viewportX };
  const rect = block.getBoundingClientRect();
  const style = getComputedStyle(block);
  const borderLeft = Number.parseFloat(style.borderLeftWidth) || 0;
  const borderTop = Number.parseFloat(style.borderTopWidth) || 0;
  return {
    left: viewportX - rect.left - borderLeft,
    top: viewportY - rect.top - borderTop
  };
}
function gridOverlayRoot(from) {
  const root = from.getRootNode();
  if (root instanceof ShadowRoot) {
    for (const child of Array.from(root.children)) {
      if (child instanceof HTMLElement && child.hasAttribute(OVERLAY_ATTR)) {
        return child;
      }
    }
    const layer = document.createElement("div");
    layer.setAttribute(OVERLAY_ATTR, "");
    root.appendChild(layer);
    return layer;
  }
  return document.body;
}
function focusable$1(root) {
  return Array.from(
    root.querySelectorAll(
      'button, input, select, textarea, [tabindex]:not([tabindex="-1"])'
    )
  ).filter((el) => !el.hasAttribute("disabled"));
}
function DateFilter({
  label,
  value,
  filter,
  onChange
}) {
  const spec = resolveDateFilter(filter);
  const selectRef = useRef(null);
  const dialogRef = useRef(null);
  const titleId = useId();
  const [open, setOpen] = useState(false);
  const applied = decodeRange(value);
  const [start, setStart] = useState((applied == null ? void 0 : applied.start) ?? "");
  const [end, setEnd] = useState((applied == null ? void 0 : applied.end) ?? "");
  const [error, setError] = useState("");
  const selectValue = isRangeValue(value) ? value : value || spec.defaultValue || "all";
  function closeDialog() {
    setOpen(false);
    setError("");
    queueMicrotask(() => {
      var _a;
      return (_a = selectRef.current) == null ? void 0 : _a.focus();
    });
  }
  function openDialog() {
    const current = decodeRange(value);
    setStart((current == null ? void 0 : current.start) ?? "");
    setEnd((current == null ? void 0 : current.end) ?? "");
    setError("");
    setOpen(true);
  }
  function applyRange() {
    if (start && end) {
      const startDate = new Date(start);
      const endDate = new Date(end);
      if (Number.isNaN(startDate.getTime()) || Number.isNaN(endDate.getTime())) {
        setError("Enter a valid start and end time");
        return;
      }
      if (startDate.getTime() > endDate.getTime()) {
        setError("Start time must be before or equal to end time");
        return;
      }
    }
    if (!start && !end) {
      setError("Enter a start or end time");
      return;
    }
    onChange(encodeRange(start, end));
    closeDialog();
  }
  useEffect(() => {
    if (!open) return;
    const dialog = dialogRef.current;
    const first = dialog ? focusable$1(dialog)[0] : null;
    first == null ? void 0 : first.focus();
    function onKeyDown(event) {
      var _a, _b;
      if (event.key === "Escape") {
        event.preventDefault();
        closeDialog();
        return;
      }
      if (event.key !== "Tab" || !dialogRef.current) return;
      const items = focusable$1(dialogRef.current);
      if (items.length === 0) return;
      const root = dialogRef.current.getRootNode();
      const active = root instanceof ShadowRoot || root instanceof Document ? root.activeElement : document.activeElement;
      const index = items.findIndex((item) => item === active);
      if (event.shiftKey && (index <= 0 || index === -1)) {
        event.preventDefault();
        (_a = items[items.length - 1]) == null ? void 0 : _a.focus();
      } else if (!event.shiftKey && index === items.length - 1) {
        event.preventDefault();
        (_b = items[0]) == null ? void 0 : _b.focus();
      }
    }
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, [open]);
  return /* @__PURE__ */ jsxs(Fragment, { children: [
    /* @__PURE__ */ jsxs(
      "select",
      {
        ref: selectRef,
        "aria-label": label,
        value: selectValue,
        onChange: (event) => {
          const next = event.target.value;
          if (next === RANGE_OPTION) {
            openDialog();
            return;
          }
          onChange(next);
        },
        children: [
          spec.presets.map((preset) => /* @__PURE__ */ jsx("option", { value: preset.id, children: preset.label }, preset.id)),
          isRangeValue(value) ? /* @__PURE__ */ jsx("option", { value, children: formatRangeLabel(value) }) : null,
          spec.range ? /* @__PURE__ */ jsx("option", { value: RANGE_OPTION, children: "Select Date Range…" }) : null
        ]
      }
    ),
    open && selectRef.current ? createPortal(
      /* @__PURE__ */ jsx("div", { className: "gd-grid-dialog-backdrop", children: /* @__PURE__ */ jsxs(
        "div",
        {
          ref: dialogRef,
          className: "gd-grid-dialog",
          role: "dialog",
          "aria-modal": "true",
          "aria-labelledby": titleId,
          children: [
            /* @__PURE__ */ jsx("h2", { id: titleId, children: "Time range" }),
            /* @__PURE__ */ jsxs("label", { children: [
              "Start",
              /* @__PURE__ */ jsx(
                "input",
                {
                  type: "datetime-local",
                  value: start,
                  onChange: (event) => setStart(event.target.value)
                }
              )
            ] }),
            /* @__PURE__ */ jsxs("label", { children: [
              "End",
              /* @__PURE__ */ jsx(
                "input",
                {
                  type: "datetime-local",
                  value: end,
                  onChange: (event) => setEnd(event.target.value)
                }
              )
            ] }),
            error ? /* @__PURE__ */ jsx("p", { className: "gd-grid-dialog-error", role: "alert", children: error }) : null,
            /* @__PURE__ */ jsxs("div", { className: "gd-grid-dialog-actions", children: [
              /* @__PURE__ */ jsx("button", { type: "button", className: "gd-btn", onClick: closeDialog, children: "Cancel" }),
              /* @__PURE__ */ jsx("button", { type: "button", className: "gd-btn", onClick: applyRange, children: "Apply" })
            ] })
          ]
        }
      ) }),
      gridOverlayRoot(selectRef.current)
    ) : null
  ] });
}
function isSelectFilter(column) {
  return typeof column.filter === "object" && column.filter.type === "select";
}
function normalizeSelectOptions(options) {
  if (!options) return [];
  return options.map(
    (option) => typeof option === "string" ? { value: option, label: option } : option
  );
}
function derivedSelectOptions(column, rows) {
  const seen = /* @__PURE__ */ new Set();
  for (const row of rows) {
    const text2 = formatColumnValue(resolveColumnValue(column, row));
    if (text2) seen.add(text2);
  }
  return [...seen].sort((left, right) => left.localeCompare(right, void 0, { numeric: true })).map((value) => ({ value, label: value }));
}
function selectOptionsForColumn(column, rows, mode, loaded) {
  if (!isSelectFilter(column)) return [];
  if (loaded) return loaded;
  if (column.filter.options) return normalizeSelectOptions(column.filter.options);
  if (mode === "client") return derivedSelectOptions(column, rows);
  return [];
}
function withSelectedSelectOption(options, selected) {
  if (!selected || options.some((option) => option.value === selected)) return options;
  return [{ value: selected, label: selected }, ...options];
}
function columnFilterMatches(cellText, filterValue, select) {
  if (!filterValue) return true;
  if (select) return cellText === filterValue;
  return cellText.toLowerCase().includes(filterValue.toLowerCase());
}
function defaultLayout(columns) {
  const columnVisibility = {};
  for (const col of columns) {
    if (col.hidden) columnVisibility[col.id] = false;
  }
  return {
    columnVisibility,
    columnOrder: columns.map((col) => col.id),
    columnSizing: {},
    sorting: [],
    filtersVisible: false
  };
}
function asStringArray(value) {
  if (!Array.isArray(value)) return [];
  return value.filter((item) => typeof item === "string");
}
function asVisibility(value) {
  if (!value || typeof value !== "object") return {};
  const out = {};
  for (const [key, flag] of Object.entries(value)) {
    if (typeof flag === "boolean") out[key] = flag;
  }
  return out;
}
function asSizing(value) {
  if (!value || typeof value !== "object") return {};
  const out = {};
  for (const [key, size] of Object.entries(value)) {
    if (typeof size === "number" && Number.isFinite(size) && size > 0) {
      out[key] = size;
    }
  }
  return out;
}
function asSorting(value) {
  if (!Array.isArray(value)) return [];
  const out = [];
  for (const item of value) {
    if (!item || typeof item !== "object") continue;
    const rec = item;
    if (typeof rec.id === "string") {
      out.push({ id: rec.id, desc: Boolean(rec.desc) });
    }
  }
  return out;
}
function parseLayout(raw, fallback) {
  if (!raw || typeof raw !== "object") return fallback;
  const rec = raw;
  const order = asStringArray(rec.columnOrder);
  return {
    columnVisibility: asVisibility(rec.columnVisibility),
    columnOrder: order.length ? order : fallback.columnOrder,
    columnSizing: asSizing(rec.columnSizing),
    sorting: asSorting(rec.sorting),
    filtersVisible: typeof rec.filtersVisible === "boolean" ? rec.filtersVisible : fallback.filtersVisible
  };
}
function ensureVisibleColumns(visibility, columns) {
  if (columns.length === 0) return visibility;
  if (columns.some((col) => visibility[col.id] !== false)) return visibility;
  return { ...visibility, [columns[0].id]: true };
}
function mergeColumnOrder(saved, currentIds) {
  const known = new Set(currentIds);
  const next = saved.filter((id) => known.has(id));
  for (const id of currentIds) {
    if (!next.includes(id)) next.push(id);
  }
  return next;
}
function cacheKey(gridId) {
  return `gatedock.grid.${gridId}`;
}
function readCachedLayout(gridId) {
  try {
    const raw = localStorage.getItem(cacheKey(gridId));
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}
function writeCachedLayout(gridId, layout) {
  try {
    localStorage.setItem(cacheKey(gridId), JSON.stringify(layout));
  } catch {
  }
}
const GRID_NAMESPACE = "grid";
function gridPrefURL(gridId) {
  return `/api/me/preferences/${GRID_NAMESPACE}/${encodeURIComponent(gridId)}`;
}
async function loadGridLayout(gridId, fallback) {
  const cached = parseLayout(readCachedLayout(gridId), fallback);
  try {
    const res = await fetch(gridPrefURL(gridId), {
      credentials: "same-origin",
      headers: { Accept: "application/json" }
    });
    if (res.status === 404) return cached;
    if (!res.ok) return cached;
    const body = await res.json();
    const layout = parseLayout(body.value, fallback);
    writeCachedLayout(gridId, layout);
    return layout;
  } catch {
    return cached;
  }
}
async function saveGridLayout(gridId, layout) {
  writeCachedLayout(gridId, layout);
  try {
    await fetch(gridPrefURL(gridId), {
      method: "PUT",
      credentials: "same-origin",
      headers: {
        Accept: "application/json",
        "Content-Type": "application/json"
      },
      body: JSON.stringify(layout)
    });
  } catch {
  }
}
const css = '.gd-grid {\n  display: grid;\n  gap: 0.5rem;\n  position: relative;\n}\n\n.gd-grid td:has(> input[type="checkbox"]),\n.gd-grid th:has(input[type="checkbox"]) {\n  width: 2.25rem;\n  text-align: center;\n  vertical-align: middle;\n}\n\n.gd-grid-header {\n  display: flex;\n  gap: 0.5rem;\n  align-items: flex-start;\n  justify-content: space-between;\n}\n\n.gd-grid-toolbar {\n  display: flex;\n  gap: 0.5rem;\n  flex-wrap: wrap;\n  align-items: center;\n  min-width: 0;\n  flex: 1;\n}\n\n.gd-sr-only {\n  position: absolute;\n  width: 1px;\n  height: 1px;\n  padding: 0;\n  margin: -1px;\n  overflow: hidden;\n  clip: rect(0, 0, 0, 0);\n  white-space: nowrap;\n  border: 0;\n}\n\n.gd-grid-date-indicator {\n  flex: 0 0 auto;\n  align-self: center;\n  padding: 0.12rem 0.42rem;\n  border: 1px solid #7dd3fc;\n  border-radius: 4px;\n  background: #e0f2fe;\n  color: #0369a1;\n  font-size: 0.72rem;\n  font-weight: 600;\n  letter-spacing: 0.02em;\n  line-height: 1.2;\n  white-space: nowrap;\n}\n\n.gd-grid-menu {\n  position: fixed;\n  z-index: 60;\n  width: 18rem;\n  max-width: calc(100vw - 16px);\n  padding: 0.3rem;\n  border: 1px solid #e2e8f0;\n  border-radius: 6px;\n  background: #fff;\n  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.12);\n}\n\n.gd-grid-menu [role="menuitem"] {\n  display: block;\n  width: 100%;\n  text-align: left;\n  border: 0;\n  background: transparent;\n  padding: 0.4rem 0.55rem;\n  border-radius: 4px;\n  font: inherit;\n  font-size: 0.8125rem;\n  color: #0f172a;\n  cursor: pointer;\n}\n\n.gd-grid-menu [role="menuitem"]:hover,\n.gd-grid-menu [role="menuitem"]:focus {\n  background: #f1f5f9;\n  outline: none;\n}\n\n.gd-grid-toolbar .gd-btn,\n.gd-grid .gd-btn {\n  font: inherit;\n  font-size: 0.875rem;\n  font-weight: 600;\n  padding: 0.45rem 0.75rem;\n  border: 1px solid #e2e8f0;\n  border-radius: 6px;\n  background: #fff;\n  color: #0f172a;\n  cursor: pointer;\n}\n\n.gd-grid .gd-btn.active,\n.gd-grid .gd-btn.active:hover:not(:disabled) {\n  background: #0f172a;\n  color: #fff;\n  border-color: #0f172a;\n}\n\n/* Beat `.gd-grid .gd-btn` padding. That rule is more specific than `.gd-icon-btn`,\n   so a 28px square kept 12px side padding and crushed the SVG to a sliver. */\n.gd-icon-btn,\n.gd-grid .gd-btn.gd-icon-btn,\n.gd-grid-toolbar .gd-btn.gd-icon-btn {\n  box-sizing: border-box;\n  width: 2rem;\n  height: 2rem;\n  min-width: 2rem;\n  padding: 0;\n  display: inline-flex;\n  align-items: center;\n  justify-content: center;\n  line-height: 0;\n  vertical-align: middle;\n}\n\n.gd-icon-btn svg,\n.gd-grid .gd-btn.gd-icon-btn svg {\n  display: block;\n  width: 16px;\n  height: 16px;\n  flex: 0 0 auto;\n  overflow: visible;\n}\n\n.gd-row-actions {\n  display: inline-flex;\n  align-items: center;\n  gap: 0.3rem;\n}\n\n.gd-grid-chooser {\n  display: flex;\n  flex-wrap: wrap;\n  gap: 0.35rem;\n  padding: 0.4rem 0.55rem 0.55rem;\n}\n\n.gd-grid-chip {\n  display: inline-flex;\n  align-items: center;\n  gap: 0.28rem;\n  padding: 0.12rem 0.42rem;\n  border: 1px solid #e2e8f0;\n  border-radius: 4px;\n  background: #f1f5f9;\n  color: #64748b;\n  font: inherit;\n  font-size: 0.72rem;\n  font-weight: 600;\n  letter-spacing: 0.02em;\n  line-height: 1.2;\n  white-space: nowrap;\n  cursor: pointer;\n  transition:\n    background-color 160ms ease,\n    color 160ms ease,\n    border-color 160ms ease,\n    box-shadow 160ms ease;\n}\n\n.gd-grid-chip[aria-pressed="true"] {\n  border-color: #7dd3fc;\n  background: #e0f2fe;\n  color: #0369a1;\n}\n\n.gd-grid-chip[aria-disabled="true"] {\n  cursor: not-allowed;\n  opacity: 0.72;\n}\n\n.gd-grid-chip:focus-visible {\n  outline: 2px solid #0ea5e9;\n  outline-offset: 2px;\n}\n\n.gd-grid-chip-check {\n  flex: 0 0 auto;\n}\n\n.gd-grid-chip[aria-pressed="false"] .gd-grid-chip-check {\n  visibility: hidden;\n}\n\n@media (prefers-reduced-motion: reduce) {\n  .gd-grid-chip {\n    transition: none;\n  }\n}\n\n.gd-table-wrap {\n  overflow: auto;\n  max-height: 70vh;\n}\n\n.gd-table {\n  width: 100%;\n  border-collapse: separate;\n  border-spacing: 0;\n  font-size: 0.875rem;\n}\n\n.gd-table th,\n.gd-table td {\n  text-align: left;\n  border-bottom: 1px solid #e2e8f0;\n  vertical-align: top;\n}\n\n.gd-grid-comfortable .gd-table th,\n.gd-grid-comfortable .gd-table td {\n  padding: 0.5rem;\n}\n\n.gd-grid-compact .gd-table th,\n.gd-grid-compact .gd-table td {\n  padding: 0.25rem 0.4rem;\n}\n\n.gd-grid-compact .gd-table td {\n  white-space: nowrap;\n}\n\n.gd-table thead {\n  background: #fff;\n}\n\n.gd-table th {\n  font-size: 0.75rem;\n  text-transform: uppercase;\n  letter-spacing: 0.04em;\n  color: #64748b;\n  position: sticky;\n  top: 0;\n  z-index: 3;\n  background: #fff;\n  white-space: nowrap;\n  user-select: none;\n}\n\n.gd-table thead tr:first-child th:focus-visible {\n  outline: 2px solid #0ea5e9;\n  outline-offset: -2px;\n}\n\n.gd-table th.gd-grid-sortable {\n  cursor: pointer;\n}\n\n.gd-table tbody tr.clickable {\n  cursor: pointer;\n}\n\n.gd-table tbody tr.clickable:hover {\n  background: #f8fafc;\n}\n\n.gd-table tbody tr.gd-selected {\n  background: #e0f2fe;\n}\n\n.gd-grid-drag {\n  border: 0;\n  background: transparent;\n  cursor: grab;\n  padding: 0 0.25rem 0 0;\n  color: #94a3b8;\n  font: inherit;\n}\n\n.gd-grid-resizer {\n  position: absolute;\n  right: 0;\n  top: 0;\n  height: 100%;\n  width: 6px;\n  cursor: col-resize;\n  user-select: none;\n  touch-action: none;\n}\n\n.gd-grid-filter-row th {\n  text-transform: none;\n  letter-spacing: 0;\n  font-weight: 400;\n  top: var(--gd-grid-header-row-height, 2rem);\n  z-index: 3;\n}\n\n.gd-grid-filter {\n  position: relative;\n  display: block;\n}\n\n.gd-grid-filter-icon {\n  position: absolute;\n  left: 0.35rem;\n  top: 50%;\n  transform: translateY(-50%);\n  color: #94a3b8;\n  pointer-events: none;\n}\n\n.gd-grid-filter-row input,\n.gd-grid-filter-row select {\n  width: 100%;\n  padding: 0.25rem 0.4rem;\n  border: 1px solid #e2e8f0;\n  border-radius: 4px;\n  font: inherit;\n  font-size: 0.75rem;\n  background: #fff;\n}\n\n.gd-grid-filter-row input {\n  padding-left: 1.35rem;\n}\n\n.gd-grid-status,\n.gd-grid-status-row td {\n  font-size: 0.8125rem;\n  color: #64748b;\n}\n\n.gd-grid-status-row td {\n  padding: 0.5rem 0.75rem;\n}\n\n.gd-badge {\n  display: inline-flex;\n  align-items: center;\n  justify-content: center;\n  padding: 0.12rem 0.42rem;\n  border: 1px solid #e2e8f0;\n  border-radius: 4px;\n  background: #f1f5f9;\n  color: #334155;\n  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;\n  font-size: 0.72rem;\n  font-weight: 600;\n  letter-spacing: 0.04em;\n  line-height: 1;\n  white-space: nowrap;\n}\n\n.gd-badge-success {\n  border-color: #86efac;\n  background: #dcfce7;\n  color: #15803d;\n}\n\n.gd-badge-danger {\n  border-color: #fca5a5;\n  background: #fee2e2;\n  color: #b91c1c;\n}\n\n.gd-badge-warning {\n  border-color: #fdba74;\n  background: #ffedd5;\n  color: #c2410c;\n}\n\n.gd-badge-info {\n  border-color: #7dd3fc;\n  background: #e0f2fe;\n  color: #0369a1;\n}\n\n.gd-badge-neutral {\n  border-color: #e2e8f0;\n  background: #f1f5f9;\n  color: #334155;\n}\n\n.gd-grid-empty-row td {\n  padding: 1rem 0.75rem;\n}\n\n.gd-grid-empty {\n  display: flex;\n  gap: 0.75rem;\n  align-items: center;\n  flex-wrap: wrap;\n  color: #64748b;\n}\n\n.gd-grid-dialog-backdrop {\n  position: fixed;\n  inset: 0;\n  z-index: 90;\n  display: flex;\n  align-items: center;\n  justify-content: center;\n  background: rgba(15, 23, 42, 0.35);\n}\n\n.gd-grid-dialog {\n  width: min(22rem, calc(100vw - 2rem));\n  padding: 1rem;\n  border: 1px solid #e2e8f0;\n  border-radius: 8px;\n  background: #fff;\n  box-shadow: 0 12px 32px rgba(15, 23, 42, 0.18);\n  display: grid;\n  gap: 0.65rem;\n}\n\n.gd-grid-dialog.wide {\n  width: min(36rem, calc(100vw - 2rem));\n  max-height: min(42rem, calc(100vh - 2rem));\n  overflow: hidden;\n  display: flex;\n  flex-direction: column;\n}\n\n.gd-grid-dialog.large {\n  width: min(72rem, calc(100vw - 2rem));\n  height: min(90vh, calc(100vh - 2rem));\n  max-height: calc(100vh - 2rem);\n  overflow: hidden;\n  display: flex;\n  flex-direction: column;\n}\n\n.gd-grid-dialog-body {\n  display: grid;\n  gap: 0.65rem;\n  min-height: 0;\n  min-width: 0;\n  overflow-x: hidden;\n  overflow-y: auto;\n}\n\n.gd-grid-dialog.large .gd-grid-dialog-body {\n  flex: 1;\n  display: flex;\n  flex-direction: column;\n}\n\n.gd-grid-dialog-header {\n  display: flex;\n  align-items: center;\n  justify-content: space-between;\n  gap: 0.75rem;\n}\n\n/* Beat Docked App `.gd-btn` padding so the 32px icon close stays square. */\n.gd-dialog-close,\n.gd-grid-dialog-header .gd-btn.gd-dialog-close {\n  box-sizing: border-box;\n  width: 2rem;\n  height: 2rem;\n  min-width: 2rem;\n  padding: 0;\n  border: 0;\n  border-radius: 6px;\n  background: transparent;\n  color: #64748b;\n  display: inline-flex;\n  align-items: center;\n  justify-content: center;\n  flex: 0 0 auto;\n  line-height: 0;\n}\n\n.gd-dialog-close:hover:not(:disabled),\n.gd-grid-dialog-header .gd-btn.gd-dialog-close:hover:not(:disabled) {\n  background: #f1f5f9;\n  border-color: transparent;\n  color: #0f172a;\n}\n\n.gd-dialog-close:focus-visible,\n.gd-grid-dialog-header .gd-btn.gd-dialog-close:focus-visible {\n  outline: 2px solid #0ea5e9;\n  outline-offset: 1px;\n}\n\n.gd-grid-dialog h2 {\n  margin: 0;\n  font-size: 0.95rem;\n}\n\n.gd-grid-dialog label {\n  display: grid;\n  gap: 0.25rem;\n  font-size: 0.8rem;\n  font-weight: 600;\n}\n\n.gd-grid-dialog input:not([type="checkbox"]),\n.gd-grid-dialog select,\n.gd-grid-dialog textarea {\n  box-sizing: border-box;\n  width: 100%;\n  max-width: 100%;\n  font: inherit;\n  font-weight: 400;\n  padding: 0.35rem 0.45rem;\n  border: 1px solid #e2e8f0;\n  border-radius: 4px;\n}\n\n.gd-grid-dialog label.gd-check {\n  display: flex;\n  align-items: center;\n  gap: 0.4rem;\n}\n\n.gd-grid-dialog input[type="checkbox"] {\n  width: auto;\n  margin: 0;\n}\n\n.gd-grid-dialog textarea {\n  min-height: 4.5rem;\n  resize: vertical;\n}\n\n.gd-grid-dialog-error {\n  margin: 0;\n  color: #b91c1c;\n  font-size: 0.8rem;\n}\n\n.gd-grid-dialog-actions {\n  display: flex;\n  align-items: center;\n  justify-content: flex-end;\n  gap: 0.5rem;\n  flex-shrink: 0;\n}\n\n.gd-grid-dialog-actions.has-error {\n  justify-content: space-between;\n}\n\n.gd-grid-dialog-action-buttons {\n  display: flex;\n  justify-content: flex-end;\n  gap: 0.5rem;\n  margin-left: auto;\n}\n\n.gd-grid-dialog-footer-error-slot {\n  min-width: 0;\n  margin-right: auto;\n}\n\n.gd-grid-dialog-footer-error {\n  display: inline-flex;\n  align-items: center;\n  gap: 0.3rem;\n  max-width: 100%;\n  padding: 0;\n  border: 0;\n  background: transparent;\n  color: #b91c1c;\n  font: inherit;\n  font-size: 0.75rem;\n  font-weight: 600;\n  line-height: 1.3;\n  text-align: left;\n  cursor: pointer;\n}\n\n.gd-grid-dialog-footer-error svg {\n  flex: 0 0 auto;\n}\n\n.gd-token-once {\n  margin: 12px 0;\n  padding: 12px 14px;\n  border: 2px solid #0284c7;\n  border-radius: 8px;\n  background: #f0f9ff;\n  color: #0f172a;\n}\n\n.gd-token-once-title {\n  margin: 0 0 8px;\n  font-size: 0.875rem;\n  font-weight: 700;\n}\n\n.gd-token-once-row {\n  display: flex;\n  align-items: center;\n  gap: 8px;\n}\n\n.gd-token-once-value {\n  flex: 1 1 auto;\n  min-width: 0;\n  box-sizing: border-box;\n  padding: 8px 10px;\n  border: 1px solid #7dd3fc;\n  border-radius: 6px;\n  background: #fff;\n  color: #0f172a;\n  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;\n  font-size: 0.8125rem;\n  line-height: 1.4;\n}\n\n.gd-token-once .gd-btn.gd-icon-btn {\n  flex: 0 0 auto;\n  border: 1px solid #7dd3fc;\n  border-radius: 6px;\n  background: #fff;\n  color: #0369a1;\n}\n\n.gd-token-once .gd-btn.gd-icon-btn:hover:not(:disabled) {\n  background: #e0f2fe;\n  border-color: #0284c7;\n}\n\n.gd-token-once-copied {\n  flex: 0 0 auto;\n  color: #0369a1;\n  font-size: 0.8125rem;\n  font-weight: 600;\n}\n\n.gd-token-once-note {\n  margin: 8px 0 0;\n  color: #0c4a6e;\n  font-size: 0.8125rem;\n}\n\n.gd-token-section {\n  display: grid;\n  gap: 8px;\n}\n\n.gd-token-list-head {\n  display: flex;\n  align-items: center;\n  justify-content: space-between;\n  gap: 0.75rem;\n}\n\n.gd-token-list-head .gd-token-list-heading {\n  display: flex;\n  align-items: center;\n  gap: 8px;\n  margin: 0;\n  font-size: 1rem;\n}\n\n.gd-token-list-head .gd-btn.gd-icon-btn {\n  flex: 0 0 auto;\n  border: 1px solid #e2e8f0;\n  border-radius: 6px;\n  background: #fff;\n  color: #0f172a;\n}\n\n.gd-token-list-head .gd-btn.gd-icon-btn:hover:not(:disabled) {\n  background: #f1f5f9;\n  border-color: #cbd5e1;\n}\n\n.gd-token-list-head .gd-btn.gd-icon-btn:disabled {\n  opacity: 0.6;\n  cursor: not-allowed;\n}\n\n.gd-token-list {\n  list-style: none;\n  margin: 12px 0 0;\n  padding: 0;\n  display: grid;\n  gap: 8px;\n}\n\n.gd-token-card {\n  padding: 10px 12px;\n  border: 1px solid #e2e8f0;\n  border-radius: 8px;\n  background: #fff;\n}\n\n.gd-token-card-main {\n  display: flex;\n  flex-wrap: wrap;\n  align-items: center;\n  gap: 8px;\n  min-width: 0;\n}\n\n.gd-token-card-principal {\n  display: inline-flex;\n  align-items: center;\n  gap: 6px;\n  min-width: 0;\n}\n\n.gd-token-card-principal-type {\n  font-size: 0.6875rem;\n  font-weight: 600;\n  letter-spacing: 0.02em;\n  text-transform: uppercase;\n  color: #475569;\n  background: #f1f5f9;\n  border-radius: 999px;\n  padding: 1px 7px;\n}\n\n.gd-token-card-principal-name {\n  font-size: 0.8125rem;\n  color: #334155;\n}\n\n.gd-token-card-name {\n  font-weight: 600;\n  color: #0f172a;\n}\n\n.gd-token-card-desc {\n  max-width: 16rem;\n  overflow: hidden;\n  text-overflow: ellipsis;\n  white-space: nowrap;\n  color: #64748b;\n  font-size: 0.8125rem;\n}\n\n.gd-token-card-prefix {\n  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;\n  font-size: 0.75rem;\n  color: #334155;\n}\n\n.gd-token-card-status {\n  font-size: 0.75rem;\n  font-weight: 600;\n}\n\n.gd-token-card-status-active {\n  color: #047857;\n}\n\n.gd-token-card-status-revoked,\n.gd-token-card-status-expired {\n  color: #b91c1c;\n}\n\n.gd-token-card-actions {\n  display: inline-flex;\n  align-items: center;\n  gap: 8px;\n  margin-left: auto;\n  flex-wrap: wrap;\n}\n\n.gd-token-card-actions .gd-btn.gd-icon-btn {\n  flex: 0 0 auto;\n  border: 1px solid #e2e8f0;\n  border-radius: 6px;\n  background: #fff;\n  color: #0f172a;\n}\n\n.gd-token-card-actions .gd-btn.gd-icon-btn:hover:not(:disabled) {\n  background: #f1f5f9;\n  border-color: #cbd5e1;\n}\n\n.gd-token-card-actions .gd-btn.gd-token-delete-icon {\n  color: #b91c1c;\n  border-color: #fecaca;\n}\n\n.gd-token-card-actions .gd-btn.gd-token-delete-icon:hover:not(:disabled) {\n  background: #fef2f2;\n  border-color: #fca5a5;\n}\n\n.gd-token-card-meta {\n  margin: 6px 0 0;\n  color: #64748b;\n  font-size: 0.75rem;\n}\n\n.gd-token-card-meta time {\n  color: inherit;\n}\n\n.gd-token-card-scopes {\n  display: flex;\n  flex-wrap: wrap;\n  gap: 4px;\n  margin: 6px 0 0;\n  padding: 0;\n  list-style: none;\n}\n\n.gd-token-card-scope {\n  display: inline-block;\n  max-width: 100%;\n  overflow-wrap: anywhere;\n  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;\n  font-size: 0.6875rem;\n  color: #334155;\n  background: #f8fafc;\n  border: 1px solid #e2e8f0;\n  border-radius: 999px;\n  padding: 1px 7px;\n}\n\n.gd-token-card-scope-uncovered {\n  color: #991b1b;\n  background: #fef2f2;\n  border-color: #fecaca;\n}\n\n.gd-scope-uncovered td {\n  color: #991b1b;\n  background: #fef2f2;\n}\n\n.gd-scope-uncovered-note {\n  margin-top: 0.2rem;\n  color: #991b1b;\n  font-size: 0.75rem;\n  font-weight: 400;\n}\n\n.gd-token-delete {\n  display: inline-flex;\n  align-items: center;\n  gap: 6px;\n  border: 1px solid #fecaca;\n  background: #fff;\n  border-radius: 6px;\n  padding: 6px 10px;\n  color: #b91c1c;\n  font: inherit;\n  font-size: 0.875rem;\n  font-weight: 600;\n  cursor: pointer;\n}\n\n.gd-token-delete:hover:not(:disabled) {\n  background: #fef2f2;\n}\n\n.gd-token-delete:disabled {\n  opacity: 0.6;\n  cursor: not-allowed;\n}\n\n.gd-token-btn {\n  font: inherit;\n  font-size: 0.875rem;\n  font-weight: 600;\n  padding: 0.45rem 0.75rem;\n  border: 1px solid #e2e8f0;\n  border-radius: 6px;\n  background: #fff;\n  color: #0f172a;\n  cursor: pointer;\n}\n\n.gd-token-btn:hover:not(:disabled) {\n  background: #f1f5f9;\n  border-color: #cbd5e1;\n}\n\n.gd-token-btn:disabled {\n  opacity: 0.6;\n  cursor: not-allowed;\n}\n\n.gd-token-btn-primary {\n  background: #0ea5e9;\n  color: #fff;\n  border-color: #0ea5e9;\n}\n\n.gd-token-btn-danger {\n  background: #b91c1c;\n  color: #fff;\n  border-color: #b91c1c;\n}\n\n.gd-token-btn-danger:hover:not(:disabled) {\n  background: #991b1b;\n  border-color: #991b1b;\n}\n\n.gd-token-btn-primary:hover:not(:disabled) {\n  background: #0284c7;\n  border-color: #0284c7;\n}\n\n.gd-token-form {\n  display: grid;\n  gap: 0.75rem;\n  margin: 12px 0 16px;\n}\n\n.gd-token-form-identity {\n  display: grid;\n  grid-template-columns: minmax(0, 3fr) minmax(0, 7fr);\n  gap: 0.75rem;\n  align-items: start;\n}\n\n.gd-token-field,\n.gd-token-field label {\n  display: grid;\n  gap: 0.2rem;\n  font-size: 0.8rem;\n  font-weight: 600;\n}\n\n.gd-token-field .gd-token-field-label {\n  display: block;\n  text-align: left;\n  font-size: 0.75rem;\n  font-weight: 700;\n  color: #0f172a;\n}\n\n.gd-token-field input,\n.gd-token-field select {\n  box-sizing: border-box;\n  width: 100%;\n  max-width: 100%;\n  padding: 0.45rem 0.6rem;\n  border: 1px solid #e2e8f0;\n  border-radius: 6px;\n  font: inherit;\n  font-weight: 400;\n  color: #0f172a;\n  background: #fff;\n}\n\n.gd-token-field-hint,\n.gd-token-form-note {\n  color: #64748b;\n  font-weight: 400;\n  font-size: 0.75rem;\n}\n\n.gd-token-form-note {\n  margin: 0;\n  font-size: 0.8125rem;\n}\n\n.gd-token-form-actions {\n  display: flex;\n  gap: 0.5rem;\n  flex-wrap: wrap;\n}\n\n.gd-token-scopes {\n  display: grid;\n  gap: 0.35rem;\n  margin: 0;\n  padding: 0;\n  border: 0;\n}\n\n.gd-token-scopes legend {\n  padding: 0;\n  font-size: 0.8rem;\n  font-weight: 600;\n}\n\n.gd-token-scope-list {\n  display: grid;\n  gap: 4px;\n  max-height: 180px;\n  overflow: auto;\n}\n\n.gd-token-scope-item {\n  display: flex;\n  align-items: center;\n  gap: 8px;\n  font-size: 0.8125rem;\n  font-weight: 400;\n}\n\n@media (max-width: 640px) {\n  .gd-token-form-identity {\n    grid-template-columns: 1fr;\n  }\n\n  .gd-token-card-desc {\n    max-width: 100%;\n    flex: 1 1 100%;\n  }\n\n  .gd-token-card-actions {\n    margin-left: 0;\n    width: 100%;\n  }\n\n  .gd-token-card-principal {\n    flex: 1 1 100%;\n  }\n}\n\n.gd-grid-dialog .gd-btn,\n.gd-manage-grants .gd-btn {\n  font: inherit;\n  font-size: 0.875rem;\n  font-weight: 600;\n  padding: 0.45rem 0.75rem;\n  border: 1px solid #e2e8f0;\n  border-radius: 6px;\n  background: #fff;\n  color: #0f172a;\n  cursor: pointer;\n}\n\n.gd-grid-dialog .gd-btn:hover:not(:disabled),\n.gd-manage-grants .gd-btn:hover:not(:disabled) {\n  background: #f1f5f9;\n  border-color: #cbd5e1;\n}\n\n.gd-grid-dialog .gd-btn:disabled,\n.gd-manage-grants .gd-btn:disabled {\n  opacity: 0.6;\n  cursor: not-allowed;\n}\n\n.gd-grid-dialog .gd-btn-primary,\n.gd-manage-grants .gd-btn-primary {\n  background: #0ea5e9;\n  color: #fff;\n  border-color: #0ea5e9;\n}\n\n.gd-grid-dialog .gd-btn-primary:hover:not(:disabled),\n.gd-manage-grants .gd-btn-primary:hover:not(:disabled) {\n  background: #0284c7;\n  border-color: #0284c7;\n}\n\n.gd-link-btn {\n  border: 0;\n  background: transparent;\n  color: #0284c7;\n  font: inherit;\n  font-weight: 600;\n  cursor: pointer;\n  padding: 0;\n}\n\n.gd-manage-grants {\n  display: flex;\n  flex-direction: column;\n  gap: 0.5rem;\n  min-height: 0;\n  flex: 1;\n  overflow: hidden;\n}\n\n.gd-manage-grants h3 {\n  margin: 1rem 0 0;\n}\n\n.gd-manage-grants-who p {\n  margin: 0;\n}\n\n.gd-manage-grants-who ul {\n  margin: 0.35rem 0 0;\n  padding-left: 1.1rem;\n}\n\n.gd-manage-grants-who,\n.gd-manage-grants h3,\n.gd-manage-grants > input,\n.gd-manage-grants .gd-add-row,\n.gd-manage-grants > p {\n  flex-shrink: 0;\n}\n\n.gd-scroll-table.gd-manage-grants-table {\n  flex: 1 1 auto;\n  min-height: 0;\n  max-height: none;\n}\n\n.gd-muted {\n  color: #64748b;\n}\n\n.gd-inherited {\n  opacity: 0.55;\n  font-style: italic;\n}\n\n.gd-empty,\n.gd-error {\n  padding: 1rem;\n  border-radius: 8px;\n  border: 1px solid #e2e8f0;\n  background: #fff;\n}\n\n.gd-error {\n  border-color: #fecaca;\n  background: #fef2f2;\n  color: #991b1b;\n}\n\n.gd-field {\n  display: grid;\n  gap: 0.2rem;\n  font-size: 0.8rem;\n  font-weight: 600;\n}\n\n.gd-field input,\n.gd-field select,\n.gd-field textarea {\n  padding: 0.45rem 0.6rem;\n  border: 1px solid #e2e8f0;\n  border-radius: 6px;\n  font: inherit;\n  font-weight: 400;\n  color: #0f172a;\n  background: #fff;\n  box-sizing: border-box;\n  width: 100%;\n  max-width: 100%;\n}\n\n.gd-combobox {\n  position: relative;\n  min-width: 16rem;\n  flex: 1;\n}\n\n.gd-combobox-list {\n  position: fixed;\n  z-index: 100;\n  max-height: 12rem;\n  overflow: auto;\n  margin: 0;\n  padding: 0.2rem 0;\n  list-style: none;\n  background: #fff;\n  border: 1px solid #e2e8f0;\n  border-radius: 6px;\n  box-shadow: 0 8px 20px rgba(15, 23, 42, 0.12);\n}\n\n.gd-combobox-list button {\n  display: block;\n  width: 100%;\n  text-align: left;\n  border: 0;\n  background: transparent;\n  padding: 0.35rem 0.6rem;\n  font: inherit;\n  cursor: pointer;\n}\n\n.gd-combobox-list button:hover,\n.gd-combobox-list button[aria-selected="true"] {\n  background: #e0f2fe;\n}\n\n.gd-scroll-table {\n  max-height: 14rem;\n  overflow: auto;\n  border: 1px solid #e2e8f0;\n  border-radius: 6px;\n}\n\n.gd-add-row {\n  display: flex;\n  gap: 0.5rem;\n  align-items: end;\n  flex-wrap: wrap;\n}\n\n.gd-token-scope-actions {\n  display: flex;\n  flex-wrap: wrap;\n  gap: 0.5rem;\n  align-items: center;\n}\n\n.gd-token-card-scopes-changed {\n  margin: 0.2rem 0 0;\n  color: #64748b;\n  font-size: 0.75rem;\n}\n';
const STYLE_ATTR = "data-gatedock-ui";
function ensureGridStyles(host) {
  if (!host) return;
  const root = host.getRootNode();
  const parent = root instanceof ShadowRoot ? root : document.head;
  if (parent.querySelector(`style[${STYLE_ATTR}]`)) return;
  const style = document.createElement("style");
  style.setAttribute(STYLE_ATTR, "1");
  style.textContent = css;
  if (root instanceof ShadowRoot) {
    root.appendChild(style);
  } else {
    document.head.appendChild(style);
  }
}
const DEFAULT_MAX_HEIGHT = "70vh";
const DEFAULT_BATCH_SIZE = 200;
const DEFAULT_FEATURES = {
  columnChooser: true,
  resize: true,
  reorder: true,
  filters: true,
  virtualize: true,
  sorting: true
};
const SAVE_DEBOUNCE_MS = 400;
const SELECT_COLUMN_ID = "gd-select";
function renderSelectFilterOptions(options) {
  const ungrouped = options.filter((option) => !option.group);
  const groups = [];
  const byGroup = /* @__PURE__ */ new Map();
  for (const option of options) {
    if (!option.group) continue;
    const list = byGroup.get(option.group);
    if (list) {
      list.push(option);
      continue;
    }
    groups.push(option.group);
    byGroup.set(option.group, [option]);
  }
  return /* @__PURE__ */ jsxs(Fragment, { children: [
    ungrouped.map((option) => /* @__PURE__ */ jsx("option", { value: option.value, children: option.label }, option.value)),
    groups.map((group) => /* @__PURE__ */ jsx("optgroup", { label: group, children: (byGroup.get(group) ?? []).map((option) => /* @__PURE__ */ jsx("option", { value: option.value, children: option.label }, option.value)) }, group))
  ] });
}
function FilterIcon() {
  return /* @__PURE__ */ jsx(
    "svg",
    {
      className: "gd-grid-filter-icon",
      viewBox: "0 0 24 24",
      width: "12",
      height: "12",
      fill: "none",
      stroke: "currentColor",
      strokeWidth: "2",
      strokeLinecap: "round",
      strokeLinejoin: "round",
      "aria-hidden": "true",
      children: /* @__PURE__ */ jsx("polygon", { points: "22 3 2 3 10 12.46 10 19 14 21 14 12.46 22 3" })
    }
  );
}
function cssMaxHeight(maxHeight) {
  if (typeof maxHeight === "number" && Number.isFinite(maxHeight)) {
    return `${maxHeight}px`;
  }
  if (typeof maxHeight === "string" && maxHeight.trim()) return maxHeight;
  return DEFAULT_MAX_HEIGHT;
}
function resolveFeatures(features) {
  return { ...DEFAULT_FEATURES, ...features };
}
function exportEnabled(exportCsv) {
  return Boolean(exportCsv);
}
function exportFilename(exportCsv, gridId) {
  if (exportCsv && typeof exportCsv === "object" && exportCsv.filename) {
    return exportCsv.filename;
  }
  return `${gridId.replace(/\./g, "-")}.csv`;
}
function exportUrl(exportCsv) {
  if (exportCsv && typeof exportCsv === "object") return exportCsv.url;
  return void 0;
}
function isInteractiveTarget(target) {
  return target instanceof Element ? Boolean(target.closest("button, a, input, select, textarea, label")) : false;
}
const LONG_PRESS_MS = 500;
function SortableHeader({
  header,
  reorder,
  menuEnabled,
  onOpenMenu,
  children
}) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({ id: header.column.id, disabled: !reorder });
  const pressTimer = useRef(null);
  const pressOrigin = useRef(null);
  const openedByPress = useRef(false);
  const style = {
    width: header.getSize(),
    transform: CSS$1.Translate.toString(transform),
    transition,
    opacity: isDragging ? 0.7 : 1
  };
  function clearPress() {
    if (pressTimer.current != null) window.clearTimeout(pressTimer.current);
    pressTimer.current = null;
    pressOrigin.current = null;
  }
  return /* @__PURE__ */ jsxs(
    "th",
    {
      ref: setNodeRef,
      style,
      tabIndex: menuEnabled ? 0 : void 0,
      title: menuEnabled ? "Right-click for table options" : void 0,
      onKeyDown: (event) => {
        if (!menuEnabled) return;
        if (event.key === "F10" && event.shiftKey || event.key === "ContextMenu") {
          event.preventDefault();
          const rect = event.currentTarget.getBoundingClientRect();
          onOpenMenu(event.currentTarget, rect.left, rect.bottom);
        }
      },
      onPointerDown: (event) => {
        if (!menuEnabled || event.pointerType === "mouse") return;
        const cell = event.currentTarget;
        pressOrigin.current = { x: event.clientX, y: event.clientY };
        pressTimer.current = window.setTimeout(() => {
          openedByPress.current = true;
          onOpenMenu(cell, event.clientX, event.clientY);
          clearPress();
        }, LONG_PRESS_MS);
      },
      onPointerMove: (event) => {
        const origin = pressOrigin.current;
        if (!origin) return;
        if (Math.abs(event.clientX - origin.x) > 8 || Math.abs(event.clientY - origin.y) > 8) {
          clearPress();
        }
      },
      onPointerUp: clearPress,
      onPointerCancel: clearPress,
      onClickCapture: (event) => {
        if (!openedByPress.current) return;
        event.preventDefault();
        event.stopPropagation();
        openedByPress.current = false;
      },
      children: [
        reorder ? /* @__PURE__ */ jsx(
          "button",
          {
            type: "button",
            className: "gd-grid-drag",
            "aria-label": `Reorder ${String(header.column.columnDef.header ?? header.column.id)}`,
            ...attributes,
            ...listeners,
            children: "⋮⋮"
          }
        ) : null,
        children
      ]
    }
  );
}
function SelectAllCheckbox({
  view
}) {
  const ref = useRef(null);
  const visibleIds = view.current.visibleIds;
  const selectedVisible = visibleIds.filter((id) => view.current.selected.has(id)).length;
  const all = visibleIds.length > 0 && selectedVisible === visibleIds.length;
  const some = selectedVisible > 0 && !all;
  useEffect(() => {
    if (ref.current) ref.current.indeterminate = some;
  }, [some]);
  return /* @__PURE__ */ jsx(
    "input",
    {
      ref,
      type: "checkbox",
      "aria-label": "Select all visible rows",
      checked: all,
      onClick: (event) => event.stopPropagation(),
      onChange: () => {
        var _a, _b;
        const next = new Set(view.current.selected);
        if (all) {
          for (const id of view.current.visibleIds) next.delete(id);
        } else {
          for (const id of view.current.visibleIds) next.add(id);
        }
        (_b = (_a = view.current).onChange) == null ? void 0 : _b.call(_a, [...next]);
      }
    }
  );
}
function DataGrid({
  gridId,
  columns,
  rows,
  rowKey,
  onRowClick,
  rowClassName,
  selectable = false,
  selectedIds,
  onSelectedIdsChange,
  density = "comfortable",
  exportCsv,
  features: featuresProp,
  mode = "client",
  server,
  toolbar,
  empty,
  maxHeight
}) {
  var _a;
  const features = resolveFeatures(featuresProp);
  const rootRef = useRef(null);
  const scrollRef = useRef(null);
  const menuReturnRef = useRef(null);
  const menuRef = useRef(null);
  const menuHintId = `gd-grid-menu-hint-${gridId.replace(/[^a-zA-Z0-9_-]/g, "-")}`;
  const columnKey = columns.map((col) => `${col.id}:${col.hidden ? 1 : 0}`).join("|");
  const selectLoadKey = columns.map(
    (col) => isSelectFilter(col) && col.filter.loadOptions ? `${col.id}:${col.filter.optionsKey ?? ""}` : ""
  ).join("|");
  const columnsRef = useRef(columns);
  columnsRef.current = columns;
  const defaults = useMemo(() => defaultLayout(columns), [columnKey]);
  const [layout, setLayout] = useState(() => {
    const cached = parseLayout(readCachedLayout(gridId), defaults);
    return {
      ...cached,
      columnVisibility: ensureVisibleColumns(
        {
          ...defaults.columnVisibility,
          ...cached.columnVisibility
        },
        columns
      )
    };
  });
  const [ready, setReady] = useState(false);
  const [chooserOpen, setChooserOpen] = useState(false);
  const [menuOpen, setMenuOpen] = useState(false);
  const [menuPos, setMenuPos] = useState({ top: 0, left: 0 });
  const [menuCss, setMenuCss] = useState({ top: 0, left: 0 });
  const [clientFilters, setClientFilters] = useState(
    () => Object.entries(defaultFilterMap(columns)).map(([id, value]) => ({ id, value }))
  );
  const [headerRowHeight, setHeaderRowHeight] = useState(0);
  const [loadedSelectOptions, setLoadedSelectOptions] = useState({});
  const headerRowRef = useRef(null);
  const saveTimer = useRef(null);
  const skipSave = useRef(true);
  useLayoutEffect(() => {
    ensureGridStyles(rootRef.current);
  }, []);
  useEffect(() => {
    const loaders = columnsRef.current.filter(
      (col) => isSelectFilter(col) && col.filter.loadOptions
    );
    if (loaders.length === 0) return;
    let cancelled = false;
    void Promise.all(
      loaders.map(async (col) => {
        if (!isSelectFilter(col) || !col.filter.loadOptions) {
          return [col.id, []];
        }
        const raw = await col.filter.loadOptions();
        return [col.id, normalizeSelectOptions(raw)];
      })
    ).then((entries) => {
      if (cancelled) return;
      setLoadedSelectOptions((prev) => {
        const next = { ...prev };
        for (const [id, options] of entries) next[id] = options;
        return next;
      });
    }).catch(() => {
    });
    return () => {
      cancelled = true;
    };
  }, [selectLoadKey]);
  useEffect(() => {
    let cancelled = false;
    skipSave.current = true;
    void loadGridLayout(gridId, defaults).then((next) => {
      if (cancelled) return;
      setLayout({
        ...next,
        columnVisibility: ensureVisibleColumns(
          {
            ...defaults.columnVisibility,
            ...next.columnVisibility
          },
          columnsRef.current
        ),
        columnOrder: mergeColumnOrder(
          next.columnOrder,
          columnsRef.current.map((col) => col.id)
        )
      });
      setReady(true);
      queueMicrotask(() => {
        skipSave.current = false;
      });
    });
    return () => {
      cancelled = true;
    };
  }, [gridId, defaults, columnKey]);
  useEffect(() => {
    if (!ready || skipSave.current) return;
    if (saveTimer.current) window.clearTimeout(saveTimer.current);
    saveTimer.current = window.setTimeout(() => {
      void saveGridLayout(gridId, layout);
    }, SAVE_DEBOUNCE_MS);
    return () => {
      if (saveTimer.current) window.clearTimeout(saveTimer.current);
    };
  }, [gridId, layout, ready]);
  const columnMap = useMemo(() => {
    const map = /* @__PURE__ */ new Map();
    for (const col of columns) map.set(col.id, col);
    return map;
  }, [columns]);
  const selectedSet = useMemo(() => new Set(selectedIds ?? []), [selectedIds]);
  const selectView = useRef({
    visibleIds: [],
    selected: selectedSet,
    onChange: onSelectedIdsChange
  });
  const defs = useMemo(
    () => {
      const dataDefs = columns.map((col) => ({
        id: col.id,
        accessorFn: (row) => resolveColumnValue(col, row),
        header: col.header,
        cell: ({ row }) => col.cell ? col.cell(row.original) : formatColumnValue(resolveColumnValue(col, row.original)),
        sortingFn: (left, right, columnId) => compareColumnValues(left.getValue(columnId), right.getValue(columnId)),
        filterFn: (row, columnId, filterValue2) => {
          const raw = String(filterValue2 ?? "");
          if (typeof col.filter === "object" && col.filter.type === "date") {
            return dateFilterMatches(
              resolveColumnValue(col, row.original),
              raw,
              resolveDateFilter(col.filter),
              /* @__PURE__ */ new Date()
            );
          }
          return columnFilterMatches(
            formatColumnValue(row.getValue(columnId)),
            raw,
            isSelectFilter(col)
          );
        },
        enableSorting: features.sorting && col.sortable !== false,
        enableColumnFilter: features.filters && col.filterable !== false,
        enableHiding: true,
        enableResizing: features.resize,
        size: layout.columnSizing[col.id] ?? col.width ?? 160,
        minSize: 60
      }));
      if (!selectable) return dataDefs;
      const selectDef = {
        id: SELECT_COLUMN_ID,
        header: () => /* @__PURE__ */ jsx(SelectAllCheckbox, { view: selectView }),
        cell: ({ row }) => {
          const id = rowKey(row.original, row.index);
          const checked = selectView.current.selected.has(id);
          return /* @__PURE__ */ jsx(
            "input",
            {
              type: "checkbox",
              "aria-label": `Select row ${id}`,
              checked,
              onClick: (event) => event.stopPropagation(),
              onChange: (event) => {
                var _a2, _b;
                const next = new Set(selectView.current.selected);
                if (event.target.checked) next.add(id);
                else next.delete(id);
                (_b = (_a2 = selectView.current).onChange) == null ? void 0 : _b.call(_a2, [...next]);
              }
            }
          );
        },
        enableSorting: false,
        enableColumnFilter: false,
        enableHiding: false,
        enableResizing: false,
        size: 36,
        minSize: 36,
        maxSize: 36
      };
      return [selectDef, ...dataDefs];
    },
    [columns, features.filters, features.resize, features.sorting, layout.columnSizing, rowKey, selectable]
  );
  const sorting = mode === "server" ? (server == null ? void 0 : server.sorting) ? [{ id: server.sorting.id, desc: server.sorting.desc }] : [] : layout.sorting;
  const visibility = layout.columnVisibility;
  const table = useReactTable({
    data: rows,
    columns: defs,
    state: {
      sorting,
      columnVisibility: visibility,
      columnOrder: selectable ? [SELECT_COLUMN_ID, ...layout.columnOrder.filter((id) => id !== SELECT_COLUMN_ID)] : layout.columnOrder,
      columnSizing: layout.columnSizing,
      columnFilters: mode === "client" ? clientFilters : []
    },
    onSortingChange: (updater) => {
      const next = typeof updater === "function" ? updater(sorting) : updater;
      const first = next[0];
      const sort = first ? { id: first.id, desc: first.desc } : null;
      if (mode === "server" && server) {
        server.onChange(serverQuery(sort, server.filters));
        return;
      }
      setLayout((prev) => ({ ...prev, sorting: next }));
    },
    onColumnVisibilityChange: (updater) => {
      setLayout((prev) => {
        const next = typeof updater === "function" ? updater(prev.columnVisibility) : updater;
        return {
          ...prev,
          columnVisibility: ensureVisibleColumns(next, columnsRef.current)
        };
      });
    },
    onColumnOrderChange: (updater) => {
      setLayout((prev) => ({
        ...prev,
        columnOrder: typeof updater === "function" ? updater(prev.columnOrder) : updater
      }));
    },
    onColumnSizingChange: (updater) => {
      setLayout((prev) => ({
        ...prev,
        columnSizing: typeof updater === "function" ? updater(prev.columnSizing) : updater
      }));
    },
    onColumnFiltersChange: setClientFilters,
    getCoreRowModel: getCoreRowModel(),
    getSortedRowModel: mode === "client" ? getSortedRowModel() : void 0,
    getFilteredRowModel: mode === "client" ? getFilteredRowModel() : void 0,
    manualSorting: mode === "server",
    manualFiltering: mode === "server",
    manualPagination: mode === "server",
    columnResizeMode: "onChange",
    enableColumnResizing: features.resize,
    enableSorting: features.sorting,
    enableFilters: features.filters,
    enableHiding: features.columnChooser
  });
  const visibleRows = table.getRowModel().rows;
  selectView.current = {
    visibleIds: visibleRows.map((row) => rowKey(row.original, row.index)),
    selected: selectedSet,
    onChange: onSelectedIdsChange
  };
  const rowHeight = density === "compact" ? 32 : 44;
  const virtualize = features.virtualize && visibleRows.length > 20;
  const virtualizer = useVirtualizer({
    count: visibleRows.length,
    getScrollElement: () => scrollRef.current,
    estimateSize: () => rowHeight,
    overscan: 8,
    enabled: virtualize
  });
  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 6 } })
  );
  function onDragEnd(event) {
    if (!features.reorder) return;
    const { active, over } = event;
    if (!over || active.id === over.id) return;
    setLayout((prev) => {
      const order = mergeColumnOrder(
        prev.columnOrder,
        columns.map((col) => col.id)
      );
      const oldIndex = order.indexOf(String(active.id));
      const newIndex = order.indexOf(String(over.id));
      if (oldIndex < 0 || newIndex < 0) return prev;
      return { ...prev, columnOrder: arrayMove(order, oldIndex, newIndex) };
    });
  }
  function serverQuery(sorting2, filters) {
    const dateCol = activeDateColumn(columns);
    const next = { sorting: sorting2, filters };
    if (dateCol && isDateFilter(dateCol)) {
      const bounds = dateFilterQuery(
        filters[dateCol.id] ?? filterDefault(dateCol),
        resolveDateFilter(dateCol.filter),
        /* @__PURE__ */ new Date()
      );
      if (bounds.since) next.since = bounds.since;
      if (bounds.until) next.until = bounds.until;
    }
    return next;
  }
  function emitServerQuery(next) {
    server == null ? void 0 : server.onChange(next);
  }
  function restoredFilters() {
    return defaultFilterMap(columns);
  }
  function resetFiltersToDefaults() {
    const defaultsMap = restoredFilters();
    if (mode === "server" && server) {
      emitServerQuery(serverQuery(server.sorting, defaultsMap));
      return;
    }
    setClientFilters(
      Object.entries(defaultsMap).map(([id, value]) => ({ id, value }))
    );
  }
  function setFiltersVisible(visible) {
    setLayout((prev) => ({ ...prev, filtersVisible: visible }));
    if (!visible) resetFiltersToDefaults();
  }
  function resetColumns() {
    setLayout((prev) => ({
      ...defaults,
      sorting: prev.sorting,
      filtersVisible: prev.filtersVisible
    }));
    resetFiltersToDefaults();
  }
  function visibleExportColumns() {
    return table.getVisibleLeafColumns().map((col) => columnMap.get(col.id)).filter((col) => Boolean(col));
  }
  function declaredExportColumns() {
    return table.getAllLeafColumns().map((col) => columnMap.get(col.id)).filter((col) => Boolean(col));
  }
  async function onExport() {
    const filename = exportFilename(exportCsv, gridId);
    const url = exportUrl(exportCsv);
    const cols = mode === "server" && url ? declaredExportColumns() : visibleExportColumns();
    if (mode === "server" && url) {
      const q = new URLSearchParams();
      q.set("columns", cols.map((col) => col.id).join(","));
      const sort = server == null ? void 0 : server.sorting;
      if (sort) {
        q.set("sort", sort.id);
        q.set("order", sort.desc ? "desc" : "asc");
      }
      for (const [key, value] of Object.entries((server == null ? void 0 : server.filters) ?? {})) {
        if (!value) continue;
        const col = columnMap.get(key);
        if (col && isDateFilter(col)) continue;
        q.set(key, value);
      }
      const dateCol = activeDateColumn(columns);
      if (dateCol && isDateFilter(dateCol)) {
        const bounds = dateFilterQuery(
          (server == null ? void 0 : server.filters[dateCol.id]) ?? filterDefault(dateCol),
          resolveDateFilter(dateCol.filter),
          /* @__PURE__ */ new Date()
        );
        if (bounds.since) q.set("since", bounds.since);
        if (bounds.until) q.set("until", bounds.until);
      } else {
        if (server == null ? void 0 : server.since) q.set("since", server.since);
        if (server == null ? void 0 : server.until) q.set("until", server.until);
      }
      const join = url.includes("?") ? "&" : "?";
      await downloadCsvUrl(`${url}${join}${q.toString()}`, filename);
      return;
    }
    const exportRows = mode === "client" ? visibleRows.map((row) => row.original) : rows;
    downloadCsv(filename, buildCsv(cols, exportRows));
  }
  function onFilterChange(columnId, value) {
    var _a2;
    if (mode === "server" && server) {
      emitServerQuery(
        serverQuery(server.sorting, { ...server.filters, [columnId]: value })
      );
      return;
    }
    (_a2 = table.getColumn(columnId)) == null ? void 0 : _a2.setFilterValue(value || void 0);
  }
  function filterValue(columnId) {
    var _a2;
    const col = columnMap.get(columnId);
    const fallback = col ? filterDefault(col) : "";
    if (mode === "server") {
      const current = server == null ? void 0 : server.filters[columnId];
      return current == null || current === "" ? fallback : current;
    }
    const value = (_a2 = table.getColumn(columnId)) == null ? void 0 : _a2.getFilterValue();
    return typeof value === "string" && value ? value : fallback;
  }
  const showReset = features.columnChooser || features.resize || features.reorder;
  const showMenu = showReset || features.columnChooser || features.filters || exportEnabled(exportCsv);
  const filtersVisible = features.filters && layout.filtersVisible;
  const dateColumn = activeDateColumn(columns);
  const dateIndicator = dateColumn && isDateFilter(dateColumn) && !filtersVisible && dateFilterIsActive(filterValue(dateColumn.id), resolveDateFilter(dateColumn.filter)) ? dateFilterLabel(filterValue(dateColumn.id), resolveDateFilter(dateColumn.filter)) : "";
  const showHeader = Boolean(toolbar) || Boolean(dateIndicator);
  function closeMenu() {
    setMenuOpen(false);
    setChooserOpen(false);
  }
  function openMenuAt(x, y, origin) {
    if (origin) menuReturnRef.current = origin;
    setMenuPos({ top: y, left: x });
    const anchor = rootRef.current;
    setMenuCss(anchor ? fixedPositionForViewportPoint(anchor, x, y) : { top: y, left: x });
    setMenuOpen(true);
  }
  function menuItems() {
    if (!menuRef.current) return [];
    return Array.from(
      menuRef.current.querySelectorAll(
        '[role="menuitem"], .gd-grid-chip'
      )
    );
  }
  useLayoutEffect(() => {
    if (!menuOpen || !menuRef.current) return;
    const menu = menuRef.current;
    const rect = menu.getBoundingClientRect();
    const pad = 8;
    let left = menuPos.left;
    let top = menuPos.top;
    if (left + rect.width > window.innerWidth - pad) {
      left = Math.max(pad, window.innerWidth - rect.width - pad);
    }
    if (top + rect.height > window.innerHeight - pad) {
      top = Math.max(pad, window.innerHeight - rect.height - pad);
    }
    if (left < pad) left = pad;
    if (top < pad) top = pad;
    if (left !== menuPos.left || top !== menuPos.top) {
      setMenuPos({ top, left });
      return;
    }
    const css2 = fixedPositionForViewportPoint(menu, left, top);
    if (css2.left !== menuCss.left || css2.top !== menuCss.top) {
      setMenuCss(css2);
    }
  }, [menuOpen, chooserOpen, menuPos.left, menuPos.top, menuCss.left, menuCss.top]);
  useEffect(() => {
    var _a2, _b;
    if (!menuOpen) return;
    (_b = (_a2 = menuRef.current) == null ? void 0 : _a2.querySelector('[role="menuitem"]')) == null ? void 0 : _b.focus();
  }, [menuOpen]);
  useEffect(() => {
    if (!menuOpen) return;
    function onPointerDown(event) {
      const path = event.composedPath();
      if (menuRef.current && path.includes(menuRef.current)) return;
      closeMenu();
    }
    function onKeyDown(event) {
      var _a2, _b, _c, _d, _e, _f, _g;
      if (event.key === "Escape") {
        event.preventDefault();
        closeMenu();
        (_a2 = menuReturnRef.current) == null ? void 0 : _a2.focus();
        return;
      }
      if (!menuRef.current) return;
      const items = menuItems();
      if (items.length === 0) return;
      const root = menuRef.current.getRootNode();
      const active = root instanceof ShadowRoot || root instanceof Document ? root.activeElement : document.activeElement;
      const index = items.findIndex((item) => item === active);
      if (event.key === "ArrowDown") {
        event.preventDefault();
        (_b = items[(index + 1 + items.length) % items.length]) == null ? void 0 : _b.focus();
      } else if (event.key === "ArrowUp") {
        event.preventDefault();
        (_c = items[(index - 1 + items.length) % items.length]) == null ? void 0 : _c.focus();
      } else if (event.key === "Home") {
        event.preventDefault();
        (_d = items[0]) == null ? void 0 : _d.focus();
      } else if (event.key === "End") {
        event.preventDefault();
        (_e = items[items.length - 1]) == null ? void 0 : _e.focus();
      } else if (event.key === "ArrowRight" && active instanceof HTMLElement) {
        if (active.getAttribute("aria-haspopup") === "true") {
          event.preventDefault();
          setChooserOpen(true);
          queueMicrotask(() => {
            var _a3, _b2;
            (_b2 = (_a3 = menuRef.current) == null ? void 0 : _a3.querySelector(".gd-grid-chip")) == null ? void 0 : _b2.focus();
          });
        } else if (active.classList.contains("gd-grid-chip")) {
          event.preventDefault();
          (_f = items[(index + 1 + items.length) % items.length]) == null ? void 0 : _f.focus();
        }
      } else if (event.key === "ArrowLeft") {
        event.preventDefault();
        if (active instanceof HTMLElement && active.classList.contains("gd-grid-chip")) {
          (_g = items[(index - 1 + items.length) % items.length]) == null ? void 0 : _g.focus();
        } else {
          setChooserOpen(false);
        }
      }
    }
    document.addEventListener("pointerdown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [menuOpen]);
  const headers = ((_a = table.getHeaderGroups()[0]) == null ? void 0 : _a.headers) ?? [];
  useLayoutEffect(() => {
    const row = headerRowRef.current;
    if (!row) return;
    const update = () => setHeaderRowHeight(row.offsetHeight);
    update();
    if (typeof ResizeObserver === "undefined") return;
    const observer = new ResizeObserver(update);
    observer.observe(row);
    return () => observer.disconnect();
  }, [density, columnKey, layout.columnSizing, features.reorder, features.filters, filtersVisible]);
  const serverRef = useRef(server);
  serverRef.current = server;
  useEffect(() => {
    if (mode !== "server") return;
    const el = scrollRef.current;
    if (!el) return;
    const maybeLoadMore = () => {
      const current = serverRef.current;
      if (!current || !current.hasMore || current.loading || current.error) return;
      const remaining = el.scrollHeight - el.scrollTop - el.clientHeight;
      if (remaining <= el.clientHeight) current.onLoadMore();
    };
    el.addEventListener("scroll", maybeLoadMore);
    maybeLoadMore();
    return () => el.removeEventListener("scroll", maybeLoadMore);
  }, [mode, rows.length, server == null ? void 0 : server.hasMore, server == null ? void 0 : server.loading, server == null ? void 0 : server.error]);
  function showingLabel() {
    const shown = rows.length.toLocaleString("en-US");
    if (mode !== "server" || (server == null ? void 0 : server.total) == null) return `Showing ${shown}`;
    const total = server.total.toLocaleString("en-US");
    return server.totalCapped ? `Showing ${shown} of ${total}+` : `Showing ${shown} of ${total}`;
  }
  function renderBodyRow(index) {
    const row = visibleRows[index];
    if (!row) return null;
    const original = row.original;
    const extra = rowClassName == null ? void 0 : rowClassName(original);
    const clickable = Boolean(onRowClick);
    const className = [clickable ? "clickable" : "", extra].filter(Boolean).join(" ");
    return /* @__PURE__ */ jsx(
      "tr",
      {
        className: className || void 0,
        onClick: onRowClick ? (event) => {
          if (isInteractiveTarget(event.target)) return;
          onRowClick(original);
        } : void 0,
        children: row.getVisibleCells().map((cell) => /* @__PURE__ */ jsx("td", { style: { width: cell.column.getSize() }, children: flexRender(cell.column.columnDef.cell, cell.getContext()) }, cell.id))
      },
      rowKey(original, index)
    );
  }
  const virtualItems = virtualize ? virtualizer.getVirtualItems() : [];
  const paddingTop = virtualize && virtualItems.length ? virtualItems[0].start : 0;
  const paddingBottom = virtualize && virtualItems.length ? virtualizer.getTotalSize() - virtualItems[virtualItems.length - 1].end : 0;
  return /* @__PURE__ */ jsxs(
    "div",
    {
      ref: rootRef,
      className: `gd-grid gd-grid-${density}`,
      "data-grid-id": gridId,
      children: [
        showMenu ? /* @__PURE__ */ jsx("span", { id: menuHintId, className: "gd-sr-only", children: "Press Shift+F10 for table options" }) : null,
        showHeader ? /* @__PURE__ */ jsxs("div", { className: "gd-grid-header", children: [
          toolbar ? /* @__PURE__ */ jsx("div", { className: "gd-grid-toolbar", children: toolbar }) : /* @__PURE__ */ jsx("span", {}),
          dateIndicator ? /* @__PURE__ */ jsx("span", { className: "gd-grid-date-indicator", children: dateIndicator }) : null
        ] }) : null,
        menuOpen && rootRef.current ? createPortal(
          /* @__PURE__ */ jsxs(
            "div",
            {
              ref: menuRef,
              className: "gd-grid-menu",
              role: "menu",
              "aria-label": "Grid actions",
              style: { top: menuCss.top, left: menuCss.left },
              children: [
                features.columnChooser ? /* @__PURE__ */ jsx(
                  "button",
                  {
                    type: "button",
                    role: "menuitem",
                    "aria-haspopup": "true",
                    "aria-expanded": chooserOpen,
                    onClick: () => setChooserOpen((open) => !open),
                    children: "Columns"
                  }
                ) : null,
                features.columnChooser && chooserOpen ? /* @__PURE__ */ jsx("div", { className: "gd-grid-chooser", role: "group", "aria-label": "Visible columns", children: table.getAllLeafColumns().map((column) => {
                  const def = columnMap.get(column.id);
                  if (!def) return null;
                  const visible = column.getIsVisible();
                  const lastVisible = visible && table.getVisibleLeafColumns().length <= 1;
                  return /* @__PURE__ */ jsxs(
                    "button",
                    {
                      type: "button",
                      className: "gd-grid-chip",
                      "aria-pressed": visible,
                      "aria-disabled": lastVisible || void 0,
                      "aria-label": visible ? `Hide column ${def.header}` : `Show column ${def.header}`,
                      title: lastVisible ? "At least one column must stay visible" : void 0,
                      onClick: () => {
                        if (lastVisible) return;
                        column.toggleVisibility(!visible);
                      },
                      onKeyDown: (event) => {
                        if (lastVisible && (event.key === " " || event.key === "Enter")) {
                          event.preventDefault();
                        }
                      },
                      children: [
                        /* @__PURE__ */ jsx(
                          "svg",
                          {
                            className: "gd-grid-chip-check",
                            viewBox: "0 0 16 16",
                            width: "10",
                            height: "10",
                            "aria-hidden": "true",
                            children: /* @__PURE__ */ jsx(
                              "path",
                              {
                                d: "M3.5 8.5 6.5 11.5 12.5 4.5",
                                fill: "none",
                                stroke: "currentColor",
                                strokeWidth: "2",
                                strokeLinecap: "round",
                                strokeLinejoin: "round"
                              }
                            )
                          }
                        ),
                        def.header
                      ]
                    },
                    column.id
                  );
                }) }) : null,
                features.filters ? /* @__PURE__ */ jsx(
                  "button",
                  {
                    type: "button",
                    role: "menuitem",
                    onClick: () => {
                      setFiltersVisible(!layout.filtersVisible);
                      closeMenu();
                    },
                    children: layout.filtersVisible ? "Hide filters" : "Show filters"
                  }
                ) : null,
                showReset ? /* @__PURE__ */ jsx(
                  "button",
                  {
                    type: "button",
                    role: "menuitem",
                    onClick: () => {
                      resetColumns();
                      closeMenu();
                    },
                    children: "Reset columns"
                  }
                ) : null,
                exportEnabled(exportCsv) ? /* @__PURE__ */ jsx(
                  "button",
                  {
                    type: "button",
                    role: "menuitem",
                    onClick: () => {
                      closeMenu();
                      void onExport();
                    },
                    children: "Export CSV"
                  }
                ) : null
              ]
            }
          ),
          gridOverlayRoot(rootRef.current)
        ) : null,
        /* @__PURE__ */ jsx(
          "div",
          {
            ref: scrollRef,
            className: `gd-table-wrap${virtualize ? " gd-grid-virtual" : ""}`,
            style: {
              maxHeight: cssMaxHeight(maxHeight),
              "--gd-grid-header-row-height": `${headerRowHeight}px`
            },
            children: /* @__PURE__ */ jsx(
              DndContext,
              {
                sensors,
                collisionDetection: closestCenter,
                onDragEnd,
                children: /* @__PURE__ */ jsxs("table", { className: "gd-table", children: [
                  /* @__PURE__ */ jsxs("thead", { children: [
                    /* @__PURE__ */ jsx(
                      "tr",
                      {
                        ref: headerRowRef,
                        "aria-haspopup": showMenu ? "menu" : void 0,
                        "aria-describedby": showMenu ? menuHintId : void 0,
                        title: showMenu ? "Right-click for table options" : void 0,
                        onContextMenu: (event) => {
                          var _a2;
                          if (!showMenu) return;
                          event.preventDefault();
                          const cell = event.target instanceof Element ? event.target.closest("th") : null;
                          const origin = cell instanceof HTMLElement ? cell : (_a2 = headerRowRef.current) == null ? void 0 : _a2.querySelector("th");
                          openMenuAt(
                            event.clientX,
                            event.clientY,
                            origin instanceof HTMLElement ? origin : null
                          );
                        },
                        children: /* @__PURE__ */ jsx(
                          SortableContext,
                          {
                            items: headers.map((header) => header.column.id),
                            strategy: horizontalListSortingStrategy,
                            children: headers.map((header) => {
                              const def = columnMap.get(header.column.id);
                              const sorted = header.column.getIsSorted();
                              return /* @__PURE__ */ jsxs(
                                SortableHeader,
                                {
                                  header,
                                  reorder: features.reorder && header.column.id !== SELECT_COLUMN_ID,
                                  menuEnabled: showMenu,
                                  onOpenMenu: (cell, x, y) => openMenuAt(x, y, cell),
                                  children: [
                                    /* @__PURE__ */ jsxs(
                                      "span",
                                      {
                                        className: header.column.getCanSort() ? "gd-grid-sortable" : void 0,
                                        onClick: header.column.getCanSort() ? header.column.getToggleSortingHandler() : void 0,
                                        children: [
                                          flexRender(
                                            header.column.columnDef.header,
                                            header.getContext()
                                          ),
                                          sorted === "asc" ? " ↑" : sorted === "desc" ? " ↓" : ""
                                        ]
                                      }
                                    ),
                                    features.resize && header.column.getCanResize() ? /* @__PURE__ */ jsx(
                                      "span",
                                      {
                                        className: "gd-grid-resizer",
                                        onMouseDown: header.getResizeHandler(),
                                        onTouchStart: header.getResizeHandler(),
                                        onClick: (event) => event.stopPropagation()
                                      }
                                    ) : null,
                                    def ? null : null
                                  ]
                                },
                                header.id
                              );
                            })
                          }
                        )
                      }
                    ),
                    filtersVisible ? /* @__PURE__ */ jsx("tr", { className: "gd-grid-filter-row", children: headers.map((header) => {
                      const def = columnMap.get(header.column.id);
                      const label = `Filter ${(def == null ? void 0 : def.header) ?? header.column.id}`;
                      return /* @__PURE__ */ jsx("th", { children: header.column.getCanFilter() && def ? isDateFilter(def) ? /* @__PURE__ */ jsx(
                        DateFilter,
                        {
                          label,
                          value: filterValue(header.column.id),
                          filter: def.filter,
                          onChange: (next) => onFilterChange(header.column.id, next)
                        }
                      ) : isSelectFilter(def) ? /* @__PURE__ */ jsxs(
                        "select",
                        {
                          "aria-label": label,
                          value: filterValue(header.column.id),
                          onChange: (event) => onFilterChange(header.column.id, event.target.value),
                          children: [
                            /* @__PURE__ */ jsx("option", { value: "", children: "Any" }),
                            renderSelectFilterOptions(
                              withSelectedSelectOption(
                                selectOptionsForColumn(
                                  def,
                                  rows,
                                  mode,
                                  isSelectFilter(def) && def.filter.loadOptions ? loadedSelectOptions[def.id] : void 0
                                ),
                                filterValue(header.column.id)
                              )
                            )
                          ]
                        }
                      ) : /* @__PURE__ */ jsxs("span", { className: "gd-grid-filter", children: [
                        /* @__PURE__ */ jsx(FilterIcon, {}),
                        /* @__PURE__ */ jsx(
                          "input",
                          {
                            "aria-label": label,
                            value: filterValue(header.column.id),
                            onChange: (event) => onFilterChange(header.column.id, event.target.value)
                          }
                        )
                      ] }) : null }, `${header.id}-filter`);
                    }) }) : null
                  ] }),
                  /* @__PURE__ */ jsxs("tbody", { children: [
                    visibleRows.length === 0 && !(mode === "server" && (server == null ? void 0 : server.loading)) ? /* @__PURE__ */ jsx("tr", { className: "gd-grid-empty-row", children: /* @__PURE__ */ jsx("td", { colSpan: Math.max(1, headers.length), children: /* @__PURE__ */ jsx("div", { className: "gd-grid-empty", children: empty ?? "No matching rows" }) }) }) : visibleRows.length === 0 ? null : virtualize ? /* @__PURE__ */ jsxs(Fragment, { children: [
                      paddingTop > 0 ? /* @__PURE__ */ jsx("tr", { children: /* @__PURE__ */ jsx(
                        "td",
                        {
                          colSpan: headers.length,
                          style: { height: paddingTop, padding: 0, border: 0 }
                        }
                      ) }) : null,
                      virtualItems.map((item) => renderBodyRow(item.index)),
                      paddingBottom > 0 ? /* @__PURE__ */ jsx("tr", { children: /* @__PURE__ */ jsx(
                        "td",
                        {
                          colSpan: headers.length,
                          style: { height: paddingBottom, padding: 0, border: 0 }
                        }
                      ) }) : null
                    ] }) : visibleRows.map((_, index) => renderBodyRow(index)),
                    mode === "server" && (server == null ? void 0 : server.loading) ? /* @__PURE__ */ jsx("tr", { className: "gd-grid-status-row", children: /* @__PURE__ */ jsx("td", { colSpan: Math.max(1, headers.length), children: "Loading more…" }) }) : null,
                    mode === "server" && (server == null ? void 0 : server.error) ? /* @__PURE__ */ jsx("tr", { className: "gd-grid-status-row", children: /* @__PURE__ */ jsxs("td", { colSpan: Math.max(1, headers.length), children: [
                      /* @__PURE__ */ jsx("span", { children: server.error }),
                      " ",
                      /* @__PURE__ */ jsx(
                        "button",
                        {
                          type: "button",
                          className: "gd-btn",
                          onClick: () => (server.onRetry ?? server.onLoadMore)(),
                          children: "Retry"
                        }
                      )
                    ] }) }) : null,
                    mode === "server" && server && !server.hasMore && !server.loading && !server.error && visibleRows.length > 0 ? /* @__PURE__ */ jsx("tr", { className: "gd-grid-status-row", children: /* @__PURE__ */ jsx("td", { colSpan: Math.max(1, headers.length), children: "End of results" }) }) : null
                  ] })
                ] })
              }
            )
          }
        ),
        mode === "server" ? /* @__PURE__ */ jsx("div", { className: "gd-grid-status", children: showingLabel() }) : null
      ]
    }
  );
}
const IconButton = forwardRef(function IconButton2({ label, title, className, children, type = "button", ...rest }, ref) {
  const localRef = useRef(null);
  useLayoutEffect(() => {
    ensureGridStyles(localRef.current);
  }, []);
  const classes = ["gd-btn", "gd-icon-btn", className].filter(Boolean).join(" ");
  return /* @__PURE__ */ jsx(
    "button",
    {
      ref: (node) => {
        localRef.current = node;
        if (typeof ref === "function") ref(node);
        else if (ref) ref.current = node;
      },
      type,
      className: classes,
      title: title ?? label,
      "aria-label": label,
      ...rest,
      children
    }
  );
});
function CloseIcon() {
  return /* @__PURE__ */ jsxs(
    "svg",
    {
      xmlns: "http://www.w3.org/2000/svg",
      width: "16",
      height: "16",
      viewBox: "0 0 24 24",
      fill: "none",
      stroke: "currentColor",
      strokeWidth: "2",
      strokeLinecap: "round",
      strokeLinejoin: "round",
      "aria-hidden": "true",
      children: [
        /* @__PURE__ */ jsx("path", { d: "M18 6 6 18" }),
        /* @__PURE__ */ jsx("path", { d: "m6 6 12 12" })
      ]
    }
  );
}
function DialogCloseButton({ onClick }) {
  return /* @__PURE__ */ jsx(IconButton, { label: "Close", className: "gd-dialog-close", onClick, children: /* @__PURE__ */ jsx(CloseIcon, {}) });
}
function focusable(root) {
  return Array.from(
    root.querySelectorAll(
      'button, input, select, textarea, [href], [tabindex]:not([tabindex="-1"])'
    )
  ).filter((el) => !el.hasAttribute("disabled") && el.tabIndex !== -1);
}
function Dialog({
  open,
  title,
  onClose,
  anchor,
  returnFocus,
  wide,
  large,
  children,
  footer,
  footerError
}) {
  const dialogRef = useRef(null);
  const titleId = useId();
  const onCloseRef = useRef(onClose);
  onCloseRef.current = onClose;
  const returnRef = useRef(returnFocus);
  returnRef.current = returnFocus;
  useEffect(() => {
    var _a;
    if (!open || !anchor) return;
    ensureGridStyles(anchor);
    const previously = returnRef.current ?? document.activeElement;
    const dialog = dialogRef.current;
    const fields = dialog ? Array.from(dialog.querySelectorAll("input, select, textarea")).filter(
      (el) => !el.hasAttribute("disabled")
    ) : [];
    (_a = fields[0] ?? (dialog ? focusable(dialog)[0] : null)) == null ? void 0 : _a.focus();
    function onKeyDown(event) {
      var _a2, _b;
      if (event.key === "Escape") {
        event.preventDefault();
        event.stopPropagation();
        onCloseRef.current();
        return;
      }
      if (event.key !== "Tab" || !dialogRef.current) return;
      const items = focusable(dialogRef.current);
      if (items.length === 0) return;
      const root = dialogRef.current.getRootNode();
      const active = root instanceof ShadowRoot || root instanceof Document ? root.activeElement : document.activeElement;
      const index = items.findIndex((item) => item === active);
      if (event.shiftKey && (index <= 0 || index === -1)) {
        event.preventDefault();
        (_a2 = items[items.length - 1]) == null ? void 0 : _a2.focus();
      } else if (!event.shiftKey && (index === items.length - 1 || index === -1)) {
        event.preventDefault();
        (_b = items[0]) == null ? void 0 : _b.focus();
      }
    }
    document.addEventListener("keydown", onKeyDown, true);
    return () => {
      document.removeEventListener("keydown", onKeyDown, true);
      queueMicrotask(() => previously == null ? void 0 : previously.focus());
    };
  }, [open, anchor]);
  if (!open || !anchor) return null;
  return createPortal(
    /* @__PURE__ */ jsx("div", { className: "gd-grid-dialog-backdrop", children: /* @__PURE__ */ jsxs(
      "div",
      {
        ref: dialogRef,
        className: large ? "gd-grid-dialog large" : wide ? "gd-grid-dialog wide" : "gd-grid-dialog",
        role: "dialog",
        "aria-modal": "true",
        "aria-labelledby": titleId,
        children: [
          /* @__PURE__ */ jsxs("div", { className: "gd-grid-dialog-header", children: [
            /* @__PURE__ */ jsx("h2", { id: titleId, children: title }),
            /* @__PURE__ */ jsx(DialogCloseButton, { onClick: onClose })
          ] }),
          /* @__PURE__ */ jsx("div", { className: "gd-grid-dialog-body", children }),
          footer || footerError ? /* @__PURE__ */ jsxs("div", { className: footerError ? "gd-grid-dialog-actions has-error" : "gd-grid-dialog-actions", children: [
            footerError ? /* @__PURE__ */ jsx("div", { className: "gd-grid-dialog-footer-error-slot", children: footerError }) : null,
            footer ? /* @__PURE__ */ jsx("div", { className: "gd-grid-dialog-action-buttons", children: footer }) : null
          ] }) : null
        ]
      }
    ) }),
    gridOverlayRoot(anchor)
  );
}
function Badge({ tone = "neutral", children }) {
  const ref = useRef(null);
  useLayoutEffect(() => {
    ensureGridStyles(ref.current);
  }, []);
  return /* @__PURE__ */ jsx("span", { ref, className: `gd-badge gd-badge-${tone}`, children });
}
function httpStatusTone(status) {
  if (status >= 500) return "danger";
  if (status >= 400) return "warning";
  if (status >= 300) return "info";
  if (status >= 200) return "success";
  return "neutral";
}
function httpMethodTone(method) {
  switch (method.toUpperCase()) {
    case "GET":
      return "success";
    case "POST":
      return "info";
    case "PUT":
    case "PATCH":
      return "warning";
    case "DELETE":
      return "danger";
    default:
      return "neutral";
  }
}
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const toKebabCase = (string) => string.replace(/([a-z0-9])([A-Z])/g, "$1-$2").toLowerCase();
const toCamelCase = (string) => string.replace(
  /^([A-Z])|[\s-_]+(\w)/g,
  (match, p1, p2) => p2 ? p2.toUpperCase() : p1.toLowerCase()
);
const toPascalCase = (string) => {
  const camelCase = toCamelCase(string);
  return camelCase.charAt(0).toUpperCase() + camelCase.slice(1);
};
const mergeClasses = (...classes) => classes.filter((className, index, array) => {
  return Boolean(className) && className.trim() !== "" && array.indexOf(className) === index;
}).join(" ").trim();
const hasA11yProp = (props) => {
  for (const prop in props) {
    if (prop.startsWith("aria-") || prop === "role" || prop === "title") {
      return true;
    }
  }
};
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
var defaultAttributes = {
  xmlns: "http://www.w3.org/2000/svg",
  width: 24,
  height: 24,
  viewBox: "0 0 24 24",
  fill: "none",
  stroke: "currentColor",
  strokeWidth: 2,
  strokeLinecap: "round",
  strokeLinejoin: "round"
};
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const Icon = forwardRef(
  ({
    color = "currentColor",
    size = 24,
    strokeWidth = 2,
    absoluteStrokeWidth,
    className = "",
    children,
    iconNode,
    ...rest
  }, ref) => createElement(
    "svg",
    {
      ref,
      ...defaultAttributes,
      width: size,
      height: size,
      stroke: color,
      strokeWidth: absoluteStrokeWidth ? Number(strokeWidth) * 24 / Number(size) : strokeWidth,
      className: mergeClasses("lucide", className),
      ...!children && !hasA11yProp(rest) && { "aria-hidden": "true" },
      ...rest
    },
    [
      ...iconNode.map(([tag, attrs]) => createElement(tag, attrs)),
      ...Array.isArray(children) ? children : [children]
    ]
  )
);
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const createLucideIcon = (iconName, iconNode) => {
  const Component = forwardRef(
    ({ className, ...props }, ref) => createElement(Icon, {
      ref,
      iconNode,
      className: mergeClasses(
        `lucide-${toKebabCase(toPascalCase(iconName))}`,
        `lucide-${iconName}`,
        className
      ),
      ...props
    })
  );
  Component.displayName = toPascalCase(iconName);
  return Component;
};
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const __iconNode$6 = [
  ["circle", { cx: "12", cy: "12", r: "10", key: "1mglay" }],
  ["path", { d: "m4.9 4.9 14.2 14.2", key: "1m5liu" }]
];
const Ban = createLucideIcon("ban", __iconNode$6);
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const __iconNode$5 = [["path", { d: "M20 6 9 17l-5-5", key: "1gmf2c" }]];
const Check = createLucideIcon("check", __iconNode$5);
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const __iconNode$4 = [
  ["rect", { width: "14", height: "14", x: "8", y: "8", rx: "2", ry: "2", key: "17jyea" }],
  ["path", { d: "M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2", key: "zix9uf" }]
];
const Copy = createLucideIcon("copy", __iconNode$4);
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const __iconNode$3 = [
  [
    "path",
    {
      d: "M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497z",
      key: "1a8usu"
    }
  ],
  ["path", { d: "m15 5 4 4", key: "1mk7zo" }]
];
const Pencil = createLucideIcon("pencil", __iconNode$3);
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const __iconNode$2 = [
  ["path", { d: "M5 12h14", key: "1ays0h" }],
  ["path", { d: "M12 5v14", key: "s699le" }]
];
const Plus = createLucideIcon("plus", __iconNode$2);
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const __iconNode$1 = [
  ["path", { d: "M3 6h18", key: "d0wm0j" }],
  ["path", { d: "M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6", key: "4alrt4" }],
  ["path", { d: "M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2", key: "v07s0e" }],
  ["line", { x1: "10", x2: "10", y1: "11", y2: "17", key: "1uufr5" }],
  ["line", { x1: "14", x2: "14", y1: "11", y2: "17", key: "xtxkd" }]
];
const Trash2 = createLucideIcon("trash-2", __iconNode$1);
/**
 * @license lucide-react v0.511.0 - ISC
 *
 * This source code is licensed under the ISC license.
 * See the LICENSE file in the root directory of this source tree.
 */
const __iconNode = [
  ["path", { d: "M18 6 6 18", key: "1bl5f8" }],
  ["path", { d: "m6 6 12 12", key: "d8bk6v" }]
];
const X = createLucideIcon("x", __iconNode);
const COPIED_MS = 2e3;
function TokenShownOnce({ token }) {
  const rootRef = useRef(null);
  const [copied, setCopied] = useState(false);
  useLayoutEffect(() => {
    ensureGridStyles(rootRef.current);
  }, []);
  useEffect(() => {
    if (!copied) return;
    const timer = window.setTimeout(() => setCopied(false), COPIED_MS);
    return () => window.clearTimeout(timer);
  }, [copied]);
  async function copyToken() {
    try {
      await navigator.clipboard.writeText(token);
      setCopied(true);
    } catch {
      setCopied(false);
    }
  }
  return /* @__PURE__ */ jsxs("div", { ref: rootRef, className: "gd-token-once", role: "status", children: [
    /* @__PURE__ */ jsx("p", { className: "gd-token-once-title", children: "Token (shown once)" }),
    /* @__PURE__ */ jsxs("div", { className: "gd-token-once-row", children: [
      /* @__PURE__ */ jsx(
        "input",
        {
          className: "gd-token-once-value",
          value: token,
          readOnly: true,
          spellCheck: false,
          "aria-label": "Token",
          onFocus: (event) => event.currentTarget.select()
        }
      ),
      /* @__PURE__ */ jsx(IconButton, { label: "Copy token", onClick: () => void copyToken(), children: copied ? /* @__PURE__ */ jsx(Check, { size: 16, "aria-hidden": "true" }) : /* @__PURE__ */ jsx(Copy, { size: 16, "aria-hidden": "true" }) }),
      copied ? /* @__PURE__ */ jsx("span", { className: "gd-token-once-copied", children: "Copied" }) : null
    ] }),
    /* @__PURE__ */ jsx("p", { className: "gd-token-once-note", children: "Copy this token now. You won't be able to see it again." })
  ] });
}
const MINUTE_MS = 6e4;
const HOUR_MS = 60 * MINUTE_MS;
const DAY_MS = 24 * HOUR_MS;
const MONTH_MS = 30 * DAY_MS;
const YEAR_MS = 365 * DAY_MS;
function parseDate(value) {
  const date = value instanceof Date ? value : new Date(value);
  return Number.isNaN(date.getTime()) ? null : date;
}
function pickUnit(absMs) {
  if (absMs < 45e3) return { unit: "second", size: 1e3 };
  if (absMs < 45 * MINUTE_MS) return { unit: "minute", size: MINUTE_MS };
  if (absMs < 22 * HOUR_MS) return { unit: "hour", size: HOUR_MS };
  if (absMs < 45 * DAY_MS) return { unit: "day", size: DAY_MS };
  if (absMs < 18 * MONTH_MS) return { unit: "month", size: MONTH_MS };
  return { unit: "year", size: YEAR_MS };
}
function formatRelativeTime(value, now = /* @__PURE__ */ new Date()) {
  const date = parseDate(value);
  if (!date) return typeof value === "string" ? value : "";
  const delta = date.getTime() - now.getTime();
  const absMs = Math.abs(delta);
  if (absMs < 45e3) return "just now";
  const { unit, size } = pickUnit(absMs);
  const amount = Math.round(delta / size);
  return new Intl.RelativeTimeFormat(void 0, { numeric: "always" }).format(amount, unit);
}
function formatExactTimestamp(value) {
  const date = parseDate(value);
  if (!date) return typeof value === "string" ? value : "";
  return new Intl.DateTimeFormat(void 0, {
    month: "short",
    day: "numeric",
    year: "numeric",
    hour: "numeric",
    minute: "2-digit",
    second: "2-digit",
    timeZoneName: "short"
  }).format(date);
}
function tokenStatus(token, now = /* @__PURE__ */ new Date()) {
  if (token.revoked_at) return "Revoked";
  if (token.expires_at) {
    const expires = parseDate(token.expires_at);
    if (expires && expires.getTime() <= now.getTime()) return "Expired";
  }
  return "Active";
}
function formatCreatedPhrase(createdAt, now = /* @__PURE__ */ new Date()) {
  return `Created ${formatRelativeTime(createdAt, now)}`;
}
function formatExpiryPhrase(expiresAt, now = /* @__PURE__ */ new Date()) {
  if (!expiresAt) return "Never expires";
  const date = parseDate(expiresAt);
  if (!date) return expiresAt;
  if (date.getTime() <= now.getTime()) return `Expired ${formatRelativeTime(date, now)}`;
  return `Expires ${formatRelativeTime(date, now)}`;
}
function formatLastUsedPhrase(lastUsedAt, now = /* @__PURE__ */ new Date()) {
  if (!lastUsedAt) return "Never used";
  return `Last used ${formatRelativeTime(lastUsedAt, now)}`;
}
function formatScopesChangedPhrase(scopesUpdatedAt, now = /* @__PURE__ */ new Date()) {
  return `Scopes changed ${formatRelativeTime(scopesUpdatedAt, now)}`;
}
function formatTokenMetaLine(token, now = /* @__PURE__ */ new Date()) {
  return [
    formatCreatedPhrase(token.created_at, now),
    formatExpiryPhrase(token.expires_at, now),
    formatLastUsedPhrase(token.last_used_at, now)
  ].join(" · ");
}
const UNCOVERED_SCOPE_NOTE = "You no longer have this permission, so this scope has no effect.";
function tokenScopePath(scope) {
  return typeof scope === "string" ? scope : scope.path;
}
function tokenScopeCovered(scope) {
  return typeof scope === "string" ? true : scope.covered !== false;
}
function tokenScopePaths(scopes) {
  return (scopes ?? []).map(tokenScopePath).filter(Boolean);
}
function uncoveredScopePaths(scopes) {
  return (scopes ?? []).filter((scope) => !tokenScopeCovered(scope)).map(tokenScopePath);
}
function TokenListCard({
  name,
  description,
  prefix,
  createdAt,
  expiresAt,
  lastUsedAt,
  revokedAt,
  showPrincipal = false,
  principalType,
  principalName,
  scopes,
  scopesUpdatedAt,
  actions
}) {
  const ref = useRef(null);
  useLayoutEffect(() => {
    ensureGridStyles(ref.current);
  }, []);
  const status = tokenStatus({ revoked_at: revokedAt, expires_at: expiresAt });
  const createdTitle = formatExactTimestamp(createdAt);
  const expiresTitle = expiresAt ? formatExactTimestamp(expiresAt) : void 0;
  const lastUsedTitle = lastUsedAt ? formatExactTimestamp(lastUsedAt) : void 0;
  const scopesChangedTitle = scopesUpdatedAt ? formatExactTimestamp(scopesUpdatedAt) : void 0;
  return /* @__PURE__ */ jsxs("li", { ref, className: "gd-token-card", children: [
    /* @__PURE__ */ jsxs("div", { className: "gd-token-card-main", children: [
      showPrincipal && (principalType || principalName) ? /* @__PURE__ */ jsxs("span", { className: "gd-token-card-principal", children: [
        principalType ? /* @__PURE__ */ jsx("span", { className: "gd-token-card-principal-type", children: principalType }) : null,
        principalName ? /* @__PURE__ */ jsx("span", { className: "gd-token-card-principal-name", children: principalName }) : null
      ] }) : null,
      /* @__PURE__ */ jsx("span", { className: "gd-token-card-name", children: name }),
      description ? /* @__PURE__ */ jsx("span", { className: "gd-token-card-desc", title: description, children: description }) : null,
      /* @__PURE__ */ jsx("code", { className: "gd-token-card-prefix", children: prefix }),
      /* @__PURE__ */ jsx("span", { className: `gd-token-card-status gd-token-card-status-${status.toLowerCase()}`, children: status }),
      actions ? /* @__PURE__ */ jsx("div", { className: "gd-token-card-actions", children: actions }) : null
    ] }),
    /* @__PURE__ */ jsxs("p", { className: "gd-token-card-meta", children: [
      /* @__PURE__ */ jsx("time", { dateTime: createdAt, title: createdTitle, children: formatCreatedPhrase(createdAt) }),
      " · ",
      expiresAt ? /* @__PURE__ */ jsx("time", { dateTime: expiresAt, title: expiresTitle, children: formatExpiryPhrase(expiresAt) }) : /* @__PURE__ */ jsx("span", { children: "Never expires" }),
      " · ",
      lastUsedAt ? /* @__PURE__ */ jsx("time", { dateTime: lastUsedAt, title: lastUsedTitle, children: formatLastUsedPhrase(lastUsedAt) }) : /* @__PURE__ */ jsx("span", { children: "Never used" })
    ] }),
    scopes && scopes.length > 0 ? /* @__PURE__ */ jsx("ul", { className: "gd-token-card-scopes", children: scopes.map((scope) => {
      const path = tokenScopePath(scope);
      const covered = tokenScopeCovered(scope);
      return /* @__PURE__ */ jsx("li", { children: /* @__PURE__ */ jsx(
        "code",
        {
          className: covered ? "gd-token-card-scope" : "gd-token-card-scope gd-token-card-scope-uncovered",
          title: covered ? void 0 : UNCOVERED_SCOPE_NOTE,
          children: path
        }
      ) }, path);
    }) }) : null,
    scopesUpdatedAt ? /* @__PURE__ */ jsx("p", { className: "gd-token-card-scopes-changed", children: /* @__PURE__ */ jsx("time", { dateTime: scopesUpdatedAt, title: scopesChangedTitle, children: formatScopesChangedPhrase(scopesUpdatedAt) }) }) : null
  ] });
}
function TokenButton({ variant = "default", className, children, type = "button", ...rest }) {
  const ref = useRef(null);
  useLayoutEffect(() => {
    ensureGridStyles(ref.current);
  }, []);
  const classes = ["gd-token-btn", variant === "primary" ? "gd-token-btn-primary" : "", className].filter(Boolean).join(" ");
  return /* @__PURE__ */ jsx("button", { ref, type, className: classes, ...rest, children });
}
function expiresInDays(choice, customDays) {
  if (choice === "never") return null;
  if (choice === "custom") return customDays;
  return Number(choice);
}
function TokenCreateForm({
  busy,
  helper,
  submitLabel = "Create token",
  children,
  onCancel,
  onCreate
}) {
  const ref = useRef(null);
  const nameId = useId();
  const descriptionId = useId();
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [expiryChoice, setExpiryChoice] = useState("30");
  const [customDays, setCustomDays] = useState(30);
  const customInvalid = expiryChoice === "custom" && customDays < 1;
  useLayoutEffect(() => {
    ensureGridStyles(ref.current);
  }, []);
  function submit(event) {
    event.preventDefault();
    void onCreate({
      name: name.trim(),
      description: description.trim(),
      expires_in_days: expiresInDays(expiryChoice, customDays)
    });
  }
  return /* @__PURE__ */ jsxs("form", { ref, className: "gd-token-form", onSubmit: submit, children: [
    /* @__PURE__ */ jsxs("div", { className: "gd-token-form-identity", children: [
      /* @__PURE__ */ jsxs("div", { className: "gd-token-field", children: [
        /* @__PURE__ */ jsx("label", { className: "gd-token-field-label", htmlFor: nameId, children: "Name" }),
        /* @__PURE__ */ jsx("input", { id: nameId, value: name, onChange: (e) => setName(e.target.value), required: true, maxLength: 128 }),
        /* @__PURE__ */ jsx("span", { className: "gd-token-field-hint", children: "The name is set at creation and cannot be changed later." })
      ] }),
      /* @__PURE__ */ jsxs("div", { className: "gd-token-field", children: [
        /* @__PURE__ */ jsx("label", { className: "gd-token-field-label", htmlFor: descriptionId, children: "Description" }),
        /* @__PURE__ */ jsx(
          "input",
          {
            id: descriptionId,
            value: description,
            onChange: (e) => setDescription(e.target.value),
            maxLength: 512
          }
        )
      ] })
    ] }),
    /* @__PURE__ */ jsxs("label", { className: "gd-token-field", children: [
      /* @__PURE__ */ jsx("span", { className: "gd-token-field-label", children: "Expires in" }),
      /* @__PURE__ */ jsxs("select", { value: expiryChoice, onChange: (e) => setExpiryChoice(e.target.value), children: [
        /* @__PURE__ */ jsx("option", { value: "1", children: "1 day" }),
        /* @__PURE__ */ jsx("option", { value: "7", children: "7 days" }),
        /* @__PURE__ */ jsx("option", { value: "30", children: "30 days" }),
        /* @__PURE__ */ jsx("option", { value: "365", children: "365 days" }),
        /* @__PURE__ */ jsx("option", { value: "never", children: "Never" }),
        /* @__PURE__ */ jsx("option", { value: "custom", children: "Custom…" })
      ] })
    ] }),
    expiryChoice === "custom" ? /* @__PURE__ */ jsxs("label", { className: "gd-token-field", children: [
      /* @__PURE__ */ jsx("span", { className: "gd-token-field-label", children: "Custom expiry days" }),
      /* @__PURE__ */ jsx(
        "input",
        {
          type: "number",
          min: 1,
          value: customDays,
          onChange: (e) => setCustomDays(Number(e.target.value) || 1)
        }
      )
    ] }) : null,
    expiryChoice === "never" ? /* @__PURE__ */ jsx("p", { className: "gd-token-form-note", children: "This token never expires. Revoke it when it's no longer needed." }) : null,
    children,
    helper ? /* @__PURE__ */ jsx("div", { className: "gd-token-form-note", children: helper }) : null,
    /* @__PURE__ */ jsxs("div", { className: "gd-token-form-actions", children: [
      /* @__PURE__ */ jsx(TokenButton, { disabled: busy, onClick: onCancel, children: "Cancel" }),
      /* @__PURE__ */ jsx(TokenButton, { variant: "primary", disabled: busy || !name.trim() || customInvalid, type: "submit", children: submitLabel })
    ] })
  ] });
}
const LIST_MAX = 192;
const GAP = 4;
function portalHost(from) {
  const root = from.getRootNode();
  if (root instanceof ShadowRoot) return root;
  return document.body;
}
function placeList(input) {
  const rect = input.getBoundingClientRect();
  const below = window.innerHeight - rect.bottom - GAP;
  const above = rect.top - GAP;
  const openUp = below < Math.min(LIST_MAX, 120) && above > below;
  const room = Math.max(80, openUp ? above : below);
  return {
    left: rect.left,
    width: rect.width,
    top: openUp ? void 0 : rect.bottom + GAP,
    bottom: openUp ? window.innerHeight - rect.top + GAP : void 0,
    maxHeight: Math.min(LIST_MAX, room)
  };
}
function FilterCombobox({
  label,
  options,
  value,
  onChange,
  placeholder,
  disabled
}) {
  const [query, setQuery] = useState("");
  const [open, setOpen] = useState(false);
  const [box, setBox] = useState(null);
  const inputRef = useRef(null);
  const blurTimer = useRef(null);
  const selected = options.find((opt) => opt.id === value);
  useEffect(() => {
    if (!value) setQuery("");
  }, [value]);
  useEffect(() => {
    return () => {
      if (blurTimer.current != null) {
        window.clearTimeout(blurTimer.current);
        blurTimer.current = null;
      }
    };
  }, []);
  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return options;
    return options.filter(
      (opt) => opt.label.toLowerCase().includes(q) || opt.id.toLowerCase().includes(q)
    );
  }, [options, query]);
  useLayoutEffect(() => {
    if (!open || disabled) {
      setBox(null);
      return;
    }
    const input = inputRef.current;
    if (!input) return;
    const update = () => setBox(placeList(input));
    update();
    window.addEventListener("resize", update);
    window.addEventListener("scroll", update, true);
    return () => {
      window.removeEventListener("resize", update);
      window.removeEventListener("scroll", update, true);
    };
  }, [open, disabled, filtered.length]);
  const host = inputRef.current ? portalHost(inputRef.current) : null;
  const list = open && !disabled && box && host ? createPortal(
    /* @__PURE__ */ jsx(
      "ul",
      {
        className: "gd-combobox-list",
        role: "listbox",
        "aria-label": `${label} options`,
        style: {
          left: box.left,
          width: box.width,
          top: box.top,
          bottom: box.bottom,
          maxHeight: box.maxHeight
        },
        children: filtered.length === 0 ? /* @__PURE__ */ jsx("li", { className: "gd-muted", children: "No matching options" }) : filtered.map((opt) => /* @__PURE__ */ jsx("li", { children: /* @__PURE__ */ jsx(
          "button",
          {
            type: "button",
            role: "option",
            "aria-selected": opt.id === value,
            onMouseDown: (e) => e.preventDefault(),
            onClick: () => {
              onChange(opt.id);
              setQuery(opt.label);
              setOpen(false);
            },
            children: opt.label
          }
        ) }, opt.id))
      }
    ),
    host
  ) : null;
  return /* @__PURE__ */ jsxs("div", { className: "gd-combobox", children: [
    /* @__PURE__ */ jsxs("label", { className: "gd-field", children: [
      label,
      /* @__PURE__ */ jsx(
        "input",
        {
          ref: inputRef,
          role: "combobox",
          "aria-label": label,
          "aria-expanded": open,
          "aria-autocomplete": "list",
          disabled,
          placeholder,
          value: open ? query : (selected == null ? void 0 : selected.label) ?? query,
          onFocus: () => {
            setOpen(true);
            setQuery((selected == null ? void 0 : selected.label) ?? "");
          },
          onChange: (e) => {
            setOpen(true);
            setQuery(e.target.value);
            onChange("");
          },
          onBlur: () => {
            if (blurTimer.current != null) window.clearTimeout(blurTimer.current);
            blurTimer.current = window.setTimeout(() => {
              blurTimer.current = null;
              setOpen(false);
            }, 120);
          }
        }
      )
    ] }),
    list
  ] });
}
function normalizePath(path) {
  const trimmed = path.trim();
  if (!trimmed) return "";
  return trimmed.startsWith("/") ? trimmed : `/${trimmed}`;
}
function matchPath(grantPath, requestPath) {
  const grant = normalizePath(grantPath);
  const request = normalizePath(requestPath);
  if (grant === "/*" || grant === "*") return true;
  if (grant === request) return true;
  if (grant.endsWith("/*")) {
    const prefix = grant.slice(0, -2);
    if (!prefix) return true;
    return request === prefix || request.startsWith(`${prefix}/`);
  }
  return false;
}
function coveredByGrants(path, grants, full = false) {
  if (full) return true;
  return grants.some((grant) => matchPath(grant, path));
}
function grantAdminPath(grantPath) {
  const path = normalizePath(grantPath);
  if (path === "/*" || path === "/") return "/IAM/Grants/*";
  return `/IAM/Grants${path}`;
}
function canDelegateGrant(access, grantPath) {
  const grants = access.effective ?? [];
  return coveredByGrants(grantPath, grants, Boolean(access.full)) || coveredByGrants(grantAdminPath(grantPath), grants, Boolean(access.full));
}
function errorText(err) {
  const raw = err instanceof Error ? err.message : "Request failed";
  try {
    const parsed = JSON.parse(raw);
    if (parsed.error) return parsed.error;
  } catch {
  }
  return raw;
}
async function uiApi(path, init) {
  const headers = new Headers(init == null ? void 0 : init.headers);
  if ((init == null ? void 0 : init.body) && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }
  if (!headers.has("Accept")) {
    headers.set("Accept", "application/json");
  }
  const res = await fetch(path, { credentials: "same-origin", ...init, headers });
  if (!res.ok) {
    const text22 = await res.text().catch(() => "");
    throw new Error(text22 || res.statusText);
  }
  const text2 = await res.text();
  if (!text2) return null;
  return JSON.parse(text2);
}
function principalLabel(row) {
  return row.display_name || row.name;
}
function isBuiltInRole(row) {
  return Boolean(row.built_in || row.managed_by === "system");
}
function isGlobalAdminRole(row) {
  return row.slug === "system:global-admin" || row.name === "global-admin" || row.id === "rol_system_global_admin";
}
function isAppAdminRole(row) {
  return row.slug === "system:app-admin" || row.name === "app-admin" || row.id === "rol_system_app_admin";
}
function isImmutableGrantRole(row) {
  return isGlobalAdminRole(row) || isAppAdminRole(row);
}
function isManagedRole(row) {
  return row.type === "role" && !isBuiltInRole(row) && Boolean(row.managed_by);
}
function catalogPaths(permissions) {
  const seen = /* @__PURE__ */ new Set();
  const out = [];
  for (const perm of permissions) {
    const path = (perm.path || "").trim();
    if (!path || seen.has(path)) continue;
    seen.add(path);
    out.push(path);
  }
  return out;
}
function directGrantRefs(principalId, grants) {
  return grants.map((grant) => ({ id: grant.id, path: grant.path, principalId }));
}
function unionDirectGrants(byPrincipal) {
  const map = /* @__PURE__ */ new Map();
  for (const grants of byPrincipal) {
    const seen = /* @__PURE__ */ new Set();
    for (const grant of grants) {
      if (seen.has(grant.path)) continue;
      seen.add(grant.path);
      const list = map.get(grant.path) ?? [];
      list.push(grant);
      map.set(grant.path, list);
    }
  }
  return [...map.entries()].map(([path, grants]) => ({ path, count: grants.length, grants })).sort((a, b) => a.path.localeCompare(b.path));
}
function inheritedSource(grant) {
  const name = grant.source_name || grant.inherited_from || "";
  if (grant.source_type && name && !name.startsWith(`${grant.source_type}:`)) {
    return `${grant.source_type}:${name}`;
  }
  return name || "inherited";
}
function inheritedGrantRows(directPaths, effective) {
  const seen = /* @__PURE__ */ new Set();
  const rows = [];
  for (const grant of effective) {
    if (!grant.inherited || directPaths.has(grant.path) || seen.has(grant.path)) continue;
    seen.add(grant.path);
    rows.push({ path: grant.path, source: inheritedSource(grant) });
  }
  return rows.sort((a, b) => a.path.localeCompare(b.path));
}
function uniquePaths(paths) {
  const seen = /* @__PURE__ */ new Set();
  const out = [];
  for (const path of paths) {
    const trimmed = path.trim();
    if (!trimmed || seen.has(trimmed)) continue;
    seen.add(trimmed);
    out.push(trimmed);
  }
  return out.sort((a, b) => a.localeCompare(b));
}
function ManageGrantsDialog({
  mode = "grants",
  principals = [],
  access = {},
  anchor,
  onClose,
  onChanged,
  scopesOpen = false,
  scopeSubject = "",
  scopes = [],
  uncoveredScopes = [],
  scopeOptions,
  effectiveGrants = [],
  onScopesChange
}) {
  const scopesMode = mode === "scopes";
  const open = scopesMode ? scopesOpen : principals.length > 0;
  const single = principals.length === 1 ? principals[0] : null;
  const [catalog, setCatalog] = useState([]);
  const [direct, setDirect] = useState([]);
  const [inherited, setInherited] = useState([]);
  const [liveGrants, setLiveGrants] = useState([...effectiveGrants]);
  const [filter, setFilter] = useState("");
  const [choice, setChoice] = useState("");
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);
  const [expanded, setExpanded] = useState(false);
  const editable = principals.filter((row) => !isManagedRole(row) && !isImmutableGrantRole(row));
  async function reloadGrants() {
    const catalogRes = await uiApi("/apps/iam/api/permissions");
    setCatalog(catalogPaths((catalogRes == null ? void 0 : catalogRes.permissions) ?? []));
    const loaded = await Promise.all(
      principals.map(async (row) => {
        const grants = await uiApi(
          `/apps/iam/api/grants?principal_type=${encodeURIComponent(row.type)}&principal_id=${encodeURIComponent(row.id)}`
        );
        return [row.id, directGrantRefs(row.id, grants ?? [])];
      })
    );
    const byPrincipal = new Map(loaded);
    setDirect(unionDirectGrants(byPrincipal.values()));
    if (principals.length === 1) {
      const only = principals[0];
      const effective = await uiApi(
        `/apps/iam/api/grants?principal_id=${encodeURIComponent(only.id)}&effective=1`
      );
      const directPaths = new Set((byPrincipal.get(only.id) ?? []).map((grant) => grant.path));
      setInherited(inheritedGrantRows(directPaths, effective ?? []));
    } else {
      setInherited([]);
    }
  }
  async function reloadScopes() {
    let options = scopeOptions ? uniquePaths(scopeOptions) : [];
    let grants = uniquePaths(effectiveGrants);
    if (!scopeOptions || scopeOptions.length === 0) {
      const res = await uiApi("/api/me/scope-options");
      options = uniquePaths((res == null ? void 0 : res.permissions) ?? []);
      if (grants.length === 0) grants = uniquePaths((res == null ? void 0 : res.effective) ?? []);
    }
    setCatalog(uniquePaths([...options, ...grants]));
    setLiveGrants(grants);
    setDirect(
      uniquePaths(scopes).map((path) => ({
        path,
        count: 1,
        grants: [{ id: path, path, principalId: "token" }]
      }))
    );
    setInherited([]);
  }
  useEffect(() => {
    if (!open) return;
    setFilter("");
    setChoice("");
    setError(null);
    setExpanded(false);
    const load = scopesMode ? reloadScopes : reloadGrants;
    load().catch((e) => setError(errorText(e)));
  }, [open, scopesMode, principals.map((row) => `${row.type}:${row.id}`).join("|"), scopes.join("|")]);
  useEffect(() => {
    ensureGridStyles(anchor ?? document.body);
  }, [anchor, open]);
  const visibleDirect = useMemo(() => {
    const q = filter.trim().toLowerCase();
    if (!q) return direct;
    return direct.filter((row) => row.path.toLowerCase().includes(q));
  }, [direct, filter]);
  const visibleInherited = useMemo(() => {
    const q = filter.trim().toLowerCase();
    if (!q) return inherited;
    return inherited.filter((row) => row.path.toLowerCase().includes(q) || row.source.toLowerCase().includes(q));
  }, [inherited, filter]);
  const heldByAll = useMemo(() => {
    const total = scopesMode ? 1 : principals.length;
    return new Set(direct.filter((row) => row.count === total).map((row) => row.path));
  }, [direct, principals.length, scopesMode]);
  const uncovered = useMemo(() => new Set(uncoveredScopes), [uncoveredScopes]);
  const grantOptions = useMemo(() => {
    if (scopesMode) {
      return catalog.filter((path) => !heldByAll.has(path) && !uncovered.has(path) && coveredByGrants(path, liveGrants)).map((path) => ({ id: path, label: path }));
    }
    return catalog.filter((path) => !heldByAll.has(path) && canDelegateGrant(access, path)).map((path) => ({ id: path, label: path }));
  }, [catalog, heldByAll, access, scopesMode, liveGrants, uncovered]);
  async function addGrant() {
    var _a;
    if (!choice) return;
    if (scopesMode) {
      if (!coveredByGrants(choice, liveGrants)) return;
      setBusy(true);
      setError(null);
      try {
        const next = uniquePaths([...scopes, choice]);
        await (onScopesChange == null ? void 0 : onScopesChange(next));
        setChoice("");
      } catch (e) {
        setError(errorText(e));
      } finally {
        setBusy(false);
      }
      return;
    }
    if (editable.length === 0) return;
    setBusy(true);
    setError(null);
    try {
      for (const row of editable) {
        const held = (_a = direct.find((grant) => grant.path === choice)) == null ? void 0 : _a.grants.some((grant) => grant.principalId === row.id);
        if (held) continue;
        await uiApi("/apps/iam/api/grants", {
          method: "POST",
          body: JSON.stringify({
            principal_type: row.type,
            principal_id: row.id,
            path: choice
          })
        });
      }
      setChoice("");
      await reloadGrants();
      onChanged == null ? void 0 : onChanged();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }
  async function removeGrant(row) {
    if (scopesMode) {
      if (!window.confirm(`Remove scope ${row.path}?`)) return;
      setBusy(true);
      setError(null);
      try {
        await (onScopesChange == null ? void 0 : onScopesChange(scopes.filter((path) => path !== row.path)));
      } catch (e) {
        setError(errorText(e));
      } finally {
        setBusy(false);
      }
      return;
    }
    const targets = row.grants.filter((grant) => editable.some((principal) => principal.id === grant.principalId));
    if (targets.length === 0) return;
    const message = principals.length === 1 ? `Delete grant ${row.path}?` : `Remove grant ${row.path} from ${targets.length} principal${targets.length === 1 ? "" : "s"}?`;
    if (!window.confirm(message)) return;
    setBusy(true);
    setError(null);
    try {
      for (const grant of targets) {
        await uiApi(`/apps/iam/api/grants?id=${encodeURIComponent(grant.id)}`, { method: "DELETE" });
      }
      await reloadGrants();
      onChanged == null ? void 0 : onChanged();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }
  const names = principals.map(principalLabel);
  const header = scopesMode ? scopeSubject || "Personal access token" : principals.length <= 3 ? names.join(", ") : `${principals.length} principals`;
  const canEdit = scopesMode || editable.length > 0;
  const title = scopesMode ? "Manage scopes" : "Manage Grants";
  const listHeading = scopesMode ? "Scopes" : "Grants";
  const filterLabel = scopesMode ? "Filter scopes" : "Filter grants";
  const emptyLabel = scopesMode ? "No scopes match this filter." : "No grants match this filter.";
  const removeLabel = (path) => scopesMode ? `Remove scope ${path}` : `Remove grant ${path}`;
  return /* @__PURE__ */ jsxs(
    Dialog,
    {
      open,
      title,
      anchor,
      large: true,
      onClose,
      footer: /* @__PURE__ */ jsx("button", { type: "button", className: "gd-btn", onClick: onClose, children: "Close" }),
      children: [
        error ? /* @__PURE__ */ jsx("div", { className: "gd-error", role: "alert", children: error }) : null,
        /* @__PURE__ */ jsxs("div", { className: "gd-manage-grants", children: [
          /* @__PURE__ */ jsxs("div", { className: "gd-manage-grants-who", children: [
            /* @__PURE__ */ jsxs("p", { children: [
              header,
              !scopesMode && principals.length > 3 ? /* @__PURE__ */ jsxs(Fragment, { children: [
                " ",
                /* @__PURE__ */ jsx("button", { type: "button", className: "gd-link-btn", onClick: () => setExpanded((on) => !on), children: expanded ? "Hide list" : "Show list" })
              ] }) : null
            ] }),
            !scopesMode && expanded ? /* @__PURE__ */ jsx("ul", { children: principals.map((row) => /* @__PURE__ */ jsx("li", { children: principalLabel(row) }, `${row.type}:${row.id}`)) }) : null
          ] }),
          /* @__PURE__ */ jsx("h3", { children: listHeading }),
          /* @__PURE__ */ jsx(
            "input",
            {
              "aria-label": filterLabel,
              placeholder: filterLabel,
              value: filter,
              onChange: (e) => setFilter(e.target.value)
            }
          ),
          /* @__PURE__ */ jsx("div", { className: "gd-scroll-table gd-manage-grants-table", children: /* @__PURE__ */ jsxs("table", { className: "gd-table", children: [
            /* @__PURE__ */ jsx("thead", { children: /* @__PURE__ */ jsxs("tr", { children: [
              /* @__PURE__ */ jsx("th", { children: "Path" }),
              scopesMode ? /* @__PURE__ */ jsx("th", { children: " " }) : single ? /* @__PURE__ */ jsx("th", { children: "Source" }) : /* @__PURE__ */ jsx("th", { children: "Principals" }),
              scopesMode ? null : /* @__PURE__ */ jsx("th", { children: " " })
            ] }) }),
            /* @__PURE__ */ jsxs("tbody", { children: [
              visibleDirect.length === 0 && visibleInherited.length === 0 ? /* @__PURE__ */ jsx("tr", { children: /* @__PURE__ */ jsx("td", { colSpan: scopesMode ? 2 : 3, children: /* @__PURE__ */ jsx("div", { className: "gd-empty gd-muted", children: emptyLabel }) }) }) : null,
              visibleDirect.map((row) => {
                const stale = scopesMode && uncovered.has(row.path);
                return /* @__PURE__ */ jsxs("tr", { className: stale ? "gd-scope-uncovered" : void 0, children: [
                  /* @__PURE__ */ jsxs("td", { children: [
                    row.path,
                    stale ? /* @__PURE__ */ jsx("div", { className: "gd-scope-uncovered-note", children: UNCOVERED_SCOPE_NOTE }) : null
                  ] }),
                  scopesMode ? null : /* @__PURE__ */ jsx("td", { children: single ? "direct" : `${row.count} of ${principals.length}` }),
                  /* @__PURE__ */ jsx("td", { children: scopesMode || editable.length > 0 && canDelegateGrant(access, row.path) ? /* @__PURE__ */ jsx(
                    IconButton,
                    {
                      label: removeLabel(row.path),
                      disabled: busy,
                      onClick: () => void removeGrant(row),
                      children: /* @__PURE__ */ jsx(X, { size: 16, "aria-hidden": "true" })
                    }
                  ) : null })
                ] }, row.path);
              }),
              visibleInherited.map((row) => /* @__PURE__ */ jsxs("tr", { className: "gd-inherited", children: [
                /* @__PURE__ */ jsx("td", { children: row.path }),
                /* @__PURE__ */ jsx("td", { title: `Inherited from ${row.source}`, children: row.source }),
                /* @__PURE__ */ jsx("td", {})
              ] }, `inh:${row.path}`))
            ] })
          ] }) }),
          canEdit && grantOptions.length > 0 ? /* @__PURE__ */ jsxs("div", { className: "gd-add-row", children: [
            /* @__PURE__ */ jsx(
              FilterCombobox,
              {
                label: "Add New",
                options: grantOptions,
                value: choice,
                onChange: setChoice,
                placeholder: "Search Permissions",
                disabled: busy
              }
            ),
            /* @__PURE__ */ jsx("button", { type: "button", className: "gd-btn gd-btn-primary", disabled: busy || !choice, onClick: () => void addGrant(), children: "Add" })
          ] }) : scopesMode ? /* @__PURE__ */ jsx("p", { className: "gd-muted", children: liveGrants.length === 0 ? "You have no effective permissions to scope." : "No more permissions to add." }) : editable.length === 0 ? /* @__PURE__ */ jsx("p", { className: "gd-muted", children: principals.every((row) => isManagedRole(row)) ? "Grants on the selected roles are managed by their apps." : "Grants on the selected principals cannot be edited here." }) : /* @__PURE__ */ jsx("p", { className: "gd-muted", children: "You can view these grants. Adding or removing a grant requires a permission you can delegate." })
        ] })
      ]
    }
  );
}
function permissionNote(kind) {
  if (kind === "service_account") return "This token always has the same permissions as this service account.";
  if (kind === "app") return "This token always has the same permissions as this app.";
  return null;
}
function TokenCreate({
  kind,
  creating,
  onCreatingChange,
  scopeChoices = [],
  effectiveGrants = [],
  onCreate
}) {
  const rootRef = useRef(null);
  const [busy, setBusy] = useState(false);
  const [shownOnce, setShownOnce] = useState(null);
  const [selectedScopes, setSelectedScopes] = useState([]);
  const [scopesOpen, setScopesOpen] = useState(false);
  const note = permissionNote(kind);
  const grants = effectiveGrants.length > 0 ? effectiveGrants : scopeChoices;
  async function create(body) {
    setBusy(true);
    try {
      const token = await onCreate({
        ...body,
        scopes: kind === "user" ? selectedScopes : []
      });
      setShownOnce(token);
      onCreatingChange(false);
      setSelectedScopes([]);
      setScopesOpen(false);
    } catch {
    } finally {
      setBusy(false);
    }
  }
  return /* @__PURE__ */ jsxs("div", { ref: rootRef, className: "gd-token-create", children: [
    shownOnce ? /* @__PURE__ */ jsx(TokenShownOnce, { token: shownOnce }) : null,
    creating ? /* @__PURE__ */ jsx(
      TokenCreateForm,
      {
        busy,
        helper: note,
        onCancel: () => {
          onCreatingChange(false);
          setSelectedScopes([]);
          setScopesOpen(false);
        },
        onCreate: create,
        children: kind === "user" ? /* @__PURE__ */ jsxs("fieldset", { className: "gd-token-scopes", children: [
          /* @__PURE__ */ jsx("legend", { children: "Scopes" }),
          /* @__PURE__ */ jsx("p", { className: "gd-token-form-note", children: "Scopes cannot exceed your current permissions. Leave scopes empty for an unscoped token that still intersects your grants at request time." }),
          /* @__PURE__ */ jsxs("div", { className: "gd-token-scope-actions", children: [
            /* @__PURE__ */ jsx(TokenButton, { disabled: busy, onClick: () => setScopesOpen(true), children: "Manage scopes" }),
            selectedScopes.length === 0 ? /* @__PURE__ */ jsx("span", { className: "gd-token-form-note", children: "No scopes selected. The token stays unscoped." }) : null
          ] }),
          selectedScopes.length > 0 ? /* @__PURE__ */ jsx("ul", { className: "gd-token-card-scopes", children: selectedScopes.map((path) => /* @__PURE__ */ jsx("li", { children: /* @__PURE__ */ jsx("code", { className: "gd-token-card-scope", children: path }) }, path)) }) : null
        ] }) : null
      }
    ) : null,
    kind === "user" ? /* @__PURE__ */ jsx(
      ManageGrantsDialog,
      {
        mode: "scopes",
        scopesOpen,
        scopeSubject: "New personal access token",
        scopes: selectedScopes,
        scopeOptions: scopeChoices,
        effectiveGrants: grants,
        anchor: rootRef.current,
        onClose: () => setScopesOpen(false),
        onScopesChange: (next) => setSelectedScopes(next)
      }
    ) : null
  ] });
}
function ConfirmDialog({
  open,
  title,
  body,
  confirmLabel,
  anchor,
  busy = false,
  onCancel,
  onConfirm
}) {
  return /* @__PURE__ */ jsx(
    Dialog,
    {
      open,
      title,
      anchor,
      onClose: onCancel,
      footer: /* @__PURE__ */ jsxs(Fragment, { children: [
        /* @__PURE__ */ jsx(TokenButton, { disabled: busy, onClick: onCancel, children: "Cancel" }),
        /* @__PURE__ */ jsx(TokenButton, { className: "gd-token-btn-danger", disabled: busy, onClick: onConfirm, children: confirmLabel })
      ] }),
      children: /* @__PURE__ */ jsx("p", { children: body })
    }
  );
}
function isUserPAT(token) {
  return !token.owner_type || token.owner_type === "user";
}
function TokenList({
  tokens,
  busy = false,
  canAct = true,
  canRevoke,
  canDelete,
  showPrincipal = false,
  showScopes = false,
  principalType,
  empty,
  heading,
  headerNote,
  canCreate = false,
  onCreate,
  createPanel,
  onRevoke,
  onDelete,
  onEditScopes
}) {
  const ref = useRef(null);
  const [revokeTarget, setRevokeTarget] = useState(null);
  useLayoutEffect(() => {
    ensureGridStyles(ref.current);
  }, []);
  const list = tokens.length === 0 ? empty ?? null : /* @__PURE__ */ jsx("ul", { className: "gd-token-list", children: tokens.map((token) => {
    const active = tokenStatus(token) === "Active";
    const userPAT = isUserPAT(token);
    return /* @__PURE__ */ jsx(
      TokenListCard,
      {
        name: token.name,
        description: token.description,
        prefix: token.prefix,
        createdAt: token.created_at,
        expiresAt: token.expires_at,
        lastUsedAt: token.last_used_at,
        revokedAt: token.revoked_at,
        showPrincipal,
        principalType: principalType ? principalType(token) : token.owner_type,
        principalName: token.owner_name || token.owner_id,
        scopes: showScopes && userPAT ? token.scopes : void 0,
        scopesUpdatedAt: showScopes && userPAT ? token.scopes_updated_at : void 0,
        actions: /* @__PURE__ */ jsxs(Fragment, { children: [
          active && onEditScopes && userPAT ? /* @__PURE__ */ jsx(
            IconButton,
            {
              label: "Edit scopes",
              disabled: busy,
              onClick: (e) => {
                e.stopPropagation();
                onEditScopes(token);
              },
              children: /* @__PURE__ */ jsx(Pencil, { size: 16, "aria-hidden": "true" })
            }
          ) : null,
          active && (canRevoke ?? canAct) ? /* @__PURE__ */ jsx(
            IconButton,
            {
              label: "Revoke token",
              disabled: busy,
              onClick: (e) => {
                e.stopPropagation();
                setRevokeTarget(token);
              },
              children: /* @__PURE__ */ jsx(Ban, { size: 16, "aria-hidden": "true" })
            }
          ) : null,
          canDelete ?? canAct ? /* @__PURE__ */ jsx(
            IconButton,
            {
              label: "Delete token",
              className: "gd-token-delete-icon",
              disabled: busy,
              onClick: (e) => {
                e.stopPropagation();
                if (!window.confirm("Delete this token? It cannot be recovered.")) return;
                void onDelete(token.id);
              },
              children: /* @__PURE__ */ jsx(Trash2, { size: 16, "aria-hidden": "true" })
            }
          ) : null
        ] })
      },
      token.id
    );
  }) });
  return /* @__PURE__ */ jsxs("div", { ref, className: heading || createPanel ? "gd-token-section" : void 0, children: [
    heading ? /* @__PURE__ */ jsxs("div", { className: "gd-token-list-head", children: [
      /* @__PURE__ */ jsx("h3", { className: "gd-token-list-heading", children: heading }),
      canCreate && onCreate ? /* @__PURE__ */ jsx(IconButton, { label: "Create token", disabled: busy, onClick: onCreate, children: /* @__PURE__ */ jsx(Plus, { size: 16, "aria-hidden": "true" }) }) : null
    ] }) : null,
    headerNote,
    createPanel,
    list,
    /* @__PURE__ */ jsx(
      ConfirmDialog,
      {
        open: Boolean(revokeTarget),
        title: "Revoke token?",
        body: revokeTarget ? `${revokeTarget.name} stops working immediately. This can't be undone.` : "",
        confirmLabel: "Revoke",
        anchor: ref.current,
        busy,
        onCancel: () => setRevokeTarget(null),
        onConfirm: () => {
          if (!revokeTarget) return;
          const id = revokeTarget.id;
          setRevokeTarget(null);
          void onRevoke(id);
        }
      }
    )
  ] });
}
function RelativeTime({ value, empty = "" }) {
  const ref = useRef(null);
  useLayoutEffect(() => {
    ensureGridStyles(ref.current);
  }, []);
  if (!value) return /* @__PURE__ */ jsx(Fragment, { children: empty });
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return /* @__PURE__ */ jsx(Fragment, { children: value });
  return /* @__PURE__ */ jsx("time", { ref, dateTime: value, title: formatExactTimestamp(date), children: formatRelativeTime(date) });
}
export {
  Badge,
  DEFAULT_BATCH_SIZE,
  DEFAULT_DATE_PRESETS,
  DEFAULT_MAX_HEIGHT,
  DataGrid,
  Dialog,
  FilterCombobox,
  IconButton,
  ManageGrantsDialog,
  RelativeTime,
  TokenButton,
  TokenCreate,
  TokenCreateForm,
  TokenList,
  TokenListCard,
  TokenShownOnce,
  UNCOVERED_SCOPE_NOTE,
  buildCsv,
  cellCsvValue,
  dateFilterBounds,
  dateFilterQuery,
  defaultLayout,
  expiresInDays,
  formatCreatedPhrase,
  formatExactTimestamp,
  formatExpiryPhrase,
  formatLastUsedPhrase,
  formatRelativeTime,
  formatScopesChangedPhrase,
  formatTokenMetaLine,
  httpMethodTone,
  httpStatusTone,
  mergeColumnOrder,
  parseLayout,
  resolveDateFilter,
  tokenScopeCovered,
  tokenScopePath,
  tokenScopePaths,
  tokenStatus,
  uncoveredScopePaths
};
