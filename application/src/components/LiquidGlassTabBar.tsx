import { GlassView, isLiquidGlassAvailable } from "expo-glass-effect";
import { Platform, Pressable, StyleSheet, Text, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import Svg, { Path, Rect } from "react-native-svg";
import { colors, fonts } from "./ui";

type TabBarProps = {
  state: {
    index: number;
    routes: { key: string; name: string }[];
  };
  emitter: {
    emit: (options: {
      type: "tabPress";
      target?: string;
      canPreventDefault: true;
    }) => { defaultPrevented: boolean };
  };
  navigateToTab: (routeKey: string) => void;
};

const TABS = [
  { name: "home", label: "Photos" },
  { name: "albums", label: "Albums" },
  { name: "search", label: "Search" },
] as const;

type TabName = (typeof TABS)[number]["name"];

function TabIcon({ name, color }: { name: TabName; color: string }) {
  if (name === "home") {
    return (
      <Svg width={22} height={22} viewBox="0 0 24 24" fill="none">
        <Rect x={3} y={4} width={15} height={13} rx={2.5} stroke={color} strokeWidth={1.9} />
        <Path
          d="M6.5 13.5L9.8 10.2C10.2 9.8 10.8 9.8 11.2 10.2L14.5 13.5"
          stroke={color}
          strokeWidth={1.9}
          strokeLinecap="round"
          strokeLinejoin="round"
        />
        <Path
          d="M7 20H18.5C19.88 20 21 18.88 21 17.5V8"
          stroke={color}
          strokeWidth={1.9}
          strokeLinecap="round"
        />
      </Svg>
    );
  }

  if (name === "albums") {
    return (
      <Svg width={22} height={22} viewBox="0 0 24 24" fill="none">
        <Rect x={4} y={6} width={16} height={14} rx={2.5} stroke={color} strokeWidth={1.9} />
        <Path d="M7.5 3.5H16.5" stroke={color} strokeWidth={1.9} strokeLinecap="round" />
        <Path
          d="M7.5 15.5L10.5 12.5C10.9 12.1 11.5 12.1 11.9 12.5L16.5 17"
          stroke={color}
          strokeWidth={1.9}
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      </Svg>
    );
  }

  return (
    <Svg width={22} height={22} viewBox="0 0 24 24" fill="none">
      <Path
        d="M11 18.5C15.1421 18.5 18.5 15.1421 18.5 11C18.5 6.85786 15.1421 3.5 11 3.5C6.85786 3.5 3.5 6.85786 3.5 11C3.5 15.1421 6.85786 18.5 11 18.5Z"
        stroke={color}
        strokeWidth={1.9}
      />
      <Path d="M16.5 16.5L20.5 20.5" stroke={color} strokeWidth={1.9} strokeLinecap="round" />
    </Svg>
  );
}

function PlusIcon() {
  return (
    <Svg width={24} height={24} viewBox="0 0 24 24" fill="none">
      <Path d="M12 5V19M5 12H19" stroke="#FFFFFF" strokeWidth={2.2} strokeLinecap="round" />
    </Svg>
  );
}

export function LiquidGlassTabBar({ state, emitter, navigateToTab }: TabBarProps) {
  const insets = useSafeAreaInsets();
  const useLiquidGlass = Platform.OS === "ios" && isLiquidGlassAvailable();
  const bottomOffset = Math.max(insets.bottom, 14);

  const tabContent = (
    <View style={s.pillInner}>
      {TABS.map((tab) => {
        const routeIndex = state.routes.findIndex((r) => r.name === tab.name);
        if (routeIndex === -1) return null;
        const route = state.routes[routeIndex];
        const focused = state.index === routeIndex;
        const tint = focused ? colors.blue : colors.ink;

        const onPress = () => {
          const event = emitter.emit({
            type: "tabPress",
            target: route.key,
            canPreventDefault: true,
          });
          if (!focused && !event.defaultPrevented) {
            navigateToTab(route.key);
          }
        };

        return (
          <Pressable
            key={tab.name}
            accessibilityRole="tab"
            accessibilityState={{ selected: focused }}
            accessibilityLabel={tab.label}
            onPress={onPress}
            style={({ pressed }) => [s.tabItem, pressed && { opacity: 0.7 }]}
          >
            <TabIcon name={tab.name} color={tint} />
            <Text style={[s.tabLabel, { color: tint, fontFamily: focused ? fonts.semi : fonts.medium }]}>
              {tab.label}
            </Text>
          </Pressable>
        );
      })}
    </View>
  );

  return (
    <View pointerEvents="box-none" style={[s.container, { paddingBottom: bottomOffset }]}>
      <View style={s.row}>
        {useLiquidGlass ? (
          <GlassView glassEffectStyle="regular" isInteractive style={s.glassPill}>
            {tabContent}
          </GlassView>
        ) : (
          <View style={[s.glassPill, s.fallbackPill]}>{tabContent}</View>
        )}

        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Upload photo"
          onPress={() => {
            // Upload logic will be wired up by the owner.
          }}
          style={({ pressed }) => [s.uploadBtn, pressed && { transform: [{ scale: 0.96 }], opacity: 0.9 }]}
        >
          <PlusIcon />
        </Pressable>
      </View>
    </View>
  );
}

const s = StyleSheet.create({
  container: {
    position: "absolute",
    left: 0,
    right: 0,
    bottom: 0,
    paddingHorizontal: 18,
    paddingTop: 8,
  },
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: 12,
  },
  glassPill: {
    flex: 1,
    height: 62,
    borderRadius: 999,
    overflow: "hidden",
    shadowColor: "#111114",
    shadowOffset: { width: 0, height: 8 },
    shadowOpacity: 0.1,
    shadowRadius: 20,
    elevation: 8,
  },
  fallbackPill: {
    backgroundColor: "rgba(248, 248, 246, 0.92)",
    borderWidth: StyleSheet.hairlineWidth,
    borderColor: colors.line,
  },
  pillInner: {
    flex: 1,
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-around",
    paddingHorizontal: 10,
  },
  tabItem: {
    flex: 1,
    height: "100%",
    alignItems: "center",
    justifyContent: "center",
    gap: 3,
  },
  tabLabel: {
    fontSize: 11,
    letterSpacing: -0.1,
  },
  uploadBtn: {
    width: 60,
    height: 60,
    borderRadius: 30,
    backgroundColor: colors.blue,
    alignItems: "center",
    justifyContent: "center",
    shadowColor: colors.blue,
    shadowOffset: { width: 0, height: 8 },
    shadowOpacity: 0.28,
    shadowRadius: 16,
    elevation: 8,
  },
});
