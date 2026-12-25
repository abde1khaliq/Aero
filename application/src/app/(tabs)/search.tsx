import { StyleSheet, Text, TextInput, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import Svg, { Path } from "react-native-svg";
import { colors, fonts } from "@/components/ui";

export default function SearchPage() {
  return (
    <SafeAreaView edges={["top"]} style={s.screen}>
      <View style={s.header}>
        <Text style={s.title}>Search</Text>
        <View style={s.searchBox}>
          <Svg width={18} height={18} viewBox="0 0 24 24" fill="none">
            <Path
              d="M11 18.5C15.1421 18.5 18.5 15.1421 18.5 11C18.5 6.85786 15.1421 3.5 11 3.5C6.85786 3.5 3.5 6.85786 3.5 11C3.5 15.1421 6.85786 18.5 11 18.5Z"
              stroke={colors.muted}
              strokeWidth={1.9}
            />
            <Path d="M16.5 16.5L20.5 20.5" stroke={colors.muted} strokeWidth={1.9} strokeLinecap="round" />
          </Svg>
          <TextInput
            editable={false}
            placeholder="Search photos, dates, and more"
            placeholderTextColor={colors.muted}
            style={s.input}
          />
        </View>
      </View>

      <View style={s.empty}>
        <View style={s.iconBadge}>
          <Svg width={26} height={26} viewBox="0 0 24 24" fill="none">
            <Path
              d="M11 18.5C15.1421 18.5 18.5 15.1421 18.5 11C18.5 6.85786 15.1421 3.5 11 3.5C6.85786 3.5 3.5 6.85786 3.5 11C3.5 15.1421 6.85786 18.5 11 18.5Z"
              stroke={colors.muted}
              strokeWidth={1.8}
            />
            <Path d="M16.5 16.5L20.5 20.5" stroke={colors.muted} strokeWidth={1.8} strokeLinecap="round" />
          </Svg>
        </View>
        <Text style={s.emptyTitle}>Search coming soon</Text>
        <Text style={s.emptySubtitle}>Quickly find moments across your entire library.</Text>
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
    gap: 14,
  },
  title: {
    fontFamily: fonts.bold,
    fontSize: 34,
    lineHeight: 40,
    letterSpacing: -1,
    color: colors.ink,
  },
  searchBox: {
    height: 48,
    borderRadius: 14,
    borderWidth: 1,
    borderColor: colors.line,
    backgroundColor: "#FFFFFF",
    paddingHorizontal: 14,
    flexDirection: "row",
    alignItems: "center",
    gap: 10,
  },
  input: {
    flex: 1,
    fontFamily: fonts.regular,
    fontSize: 16,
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
