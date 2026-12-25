import { useEffect, useRef } from "react";
import { Animated, Pressable, StyleSheet, Text, useWindowDimensions, View } from "react-native";
import Svg, { Path, Rect } from "react-native-svg";
import { Button, colors, fonts } from "./ui";

const GRID_GAP = 2;
const SKELETON_COUNT = 15;

export function SkeletonGrid() {
  const { width } = useWindowDimensions();
  const tileSize = Math.floor((width - GRID_GAP * 2) / 3);
  const pulse = useRef(new Animated.Value(0.45)).current;

  useEffect(() => {
    const anim = Animated.loop(
      Animated.sequence([
        Animated.timing(pulse, { toValue: 0.85, duration: 750, useNativeDriver: true }),
        Animated.timing(pulse, { toValue: 0.45, duration: 750, useNativeDriver: true }),
      ])
    );
    anim.start();
    return () => anim.stop();
  }, [pulse]);

  return (
    <View style={s.grid}>
      {Array.from({ length: SKELETON_COUNT }).map((_, i) => (
        <Animated.View
          key={i}
          style={[
            s.skeletonTile,
            {
              width: tileSize,
              height: tileSize,
              opacity: pulse,
              marginRight: (i + 1) % 3 === 0 ? 0 : GRID_GAP,
              marginBottom: GRID_GAP,
            },
          ]}
        />
      ))}
    </View>
  );
}

export function EmptyPhotosState() {
  return (
    <View style={s.centerBox}>
      <View style={s.iconBadge}>
        <Svg width={28} height={28} viewBox="0 0 24 24" fill="none">
          <Rect x={3} y={4} width={18} height={16} rx={3} stroke={colors.muted} strokeWidth={1.8} />
          <Path
            d="M7 15.5L10.5 12C10.9 11.6 11.5 11.6 11.9 12L17 17"
            stroke={colors.muted}
            strokeWidth={1.8}
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </Svg>
      </View>
      <Text style={s.title}>No photos yet</Text>
      <Text style={s.subtitle}>Tap the + button below when you're ready to upload your first photo.</Text>
    </View>
  );
}

export function ErrorState({
  message,
  onRetry,
  onSignOut,
  unauthorized,
}: {
  message: string;
  onRetry: () => void;
  onSignOut?: () => void;
  unauthorized?: boolean;
}) {
  return (
    <View style={s.centerBox}>
      <View style={[s.iconBadge, s.errorBadge]}>
        <Svg width={26} height={26} viewBox="0 0 24 24" fill="none">
          <Path
            d="M12 8V12.5M12 16.5H12.01M10.29 3.86L1.82 18A2 2 0 003.53 21H20.47A2 2 0 0022.18 18L13.71 3.86A2 2 0 0010.29 3.86Z"
            stroke={colors.error}
            strokeWidth={1.8}
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </Svg>
      </View>
      <Text style={s.title}>{unauthorized ? "Session expired" : "Couldn't load photos"}</Text>
      <Text style={s.subtitle}>{message}</Text>
      <View style={s.actions}>
        {unauthorized && onSignOut ? (
          <Button title="Sign in again" onPress={onSignOut} />
        ) : (
          <Button title="Try again" onPress={onRetry} />
        )}
        {!unauthorized && onSignOut && (
          <Pressable accessibilityRole="button" onPress={onSignOut} style={s.secondaryBtn}>
            <Text style={s.secondaryText}>Sign out</Text>
          </Pressable>
        )}
      </View>
    </View>
  );
}

const s = StyleSheet.create({
  grid: {
    flexDirection: "row",
    flexWrap: "wrap",
  },
  skeletonTile: {
    backgroundColor: colors.line,
  },
  centerBox: {
    flex: 1,
    alignItems: "center",
    justifyContent: "center",
    paddingHorizontal: 32,
    paddingBottom: 96,
    gap: 10,
  },
  iconBadge: {
    width: 60,
    height: 60,
    borderRadius: 30,
    backgroundColor: "#EFEFEA",
    alignItems: "center",
    justifyContent: "center",
    marginBottom: 4,
  },
  errorBadge: {
    backgroundColor: "#FDECEC",
  },
  title: {
    fontFamily: fonts.semi,
    fontSize: 20,
    letterSpacing: -0.4,
    color: colors.ink,
    textAlign: "center",
  },
  subtitle: {
    fontFamily: fonts.regular,
    fontSize: 15,
    lineHeight: 22,
    color: colors.muted,
    textAlign: "center",
  },
  actions: {
    width: "100%",
    marginTop: 12,
    gap: 8,
  },
  secondaryBtn: {
    paddingVertical: 12,
    alignItems: "center",
  },
  secondaryText: {
    fontFamily: fonts.medium,
    fontSize: 15,
    color: colors.muted,
  },
});
