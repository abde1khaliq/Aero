import { StyleSheet, Text, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import Svg, { Path, Rect } from "react-native-svg";
import { colors, fonts } from "@/components/ui";

export default function AlbumsPage() {
  return (
    <SafeAreaView edges={["top"]} style={s.screen}>
      <View style={s.header}>
        <Text style={s.title}>Albums</Text>
      </View>

      <View style={s.empty}>
        <View style={s.iconBadge}>
          <Svg width={28} height={28} viewBox="0 0 24 24" fill="none">
            <Rect x={4} y={6} width={16} height={14} rx={2.5} stroke={colors.muted} strokeWidth={1.8} />
            <Path d="M7.5 3.5H16.5" stroke={colors.muted} strokeWidth={1.8} strokeLinecap="round" />
            <Path
              d="M7.5 15.5L10.5 12.5C10.9 12.1 11.5 12.1 11.9 12.5L16.5 17"
              stroke={colors.muted}
              strokeWidth={1.8}
              strokeLinecap="round"
              strokeLinejoin="round"
            />
          </Svg>
        </View>
        <Text style={s.emptyTitle}>Albums coming soon</Text>
        <Text style={s.emptySubtitle}>Organize your photos into collections and shared albums.</Text>
      </View>
    </SafeAreaView>
  );
}

const s = StyleSheet.create({
  screen: {
    flex: 1,
    backgroundColor: colors.bg,
  },
  header: {
    paddingHorizontal: 20,
    paddingTop: 12,
    paddingBottom: 14,
  },
  title: {
    fontFamily: fonts.bold,
    fontSize: 34,
    lineHeight: 40,
    letterSpacing: -1,
    color: colors.ink,
  },
  empty: {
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
  emptyTitle: {
    fontFamily: fonts.semi,
    fontSize: 20,
    letterSpacing: -0.4,
    color: colors.ink,
  },
  emptySubtitle: {
    fontFamily: fonts.regular,
    fontSize: 15,
    lineHeight: 22,
    color: colors.muted,
    textAlign: "center",
  },
});
