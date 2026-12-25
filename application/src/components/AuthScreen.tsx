import { useRouter } from "expo-router";
import { ReactNode } from "react";
import { KeyboardAvoidingView, Platform, Pressable, ScrollView, Text } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { Logo } from "./Logo";
import { colors, fonts } from "./ui";

export function AuthScreen({ title, error, children }: { title: string; error: string; children: ReactNode }) {
  const router = useRouter();
  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: colors.bg }}>
      <KeyboardAvoidingView style={{ flex: 1 }} behavior={Platform.OS === "ios" ? "padding" : "height"}>
        <ScrollView contentContainerStyle={{ padding: 26, gap: 18 }} keyboardShouldPersistTaps="handled">
          <Pressable accessibilityRole="button" hitSlop={12}
            onPress={() => (router.canGoBack() ? router.back() : router.replace("/welcome"))}>
            <Text style={{ fontFamily: fonts.medium, fontSize: 16, color: colors.muted }}>Back</Text>
          </Pressable>
          <Logo />
          <Text style={{ fontFamily: fonts.bold, fontSize: 32, letterSpacing: -1, color: colors.ink }}>{title}</Text>
          {children}
          {!!error && <Text accessibilityLiveRegion="polite" style={{ fontFamily: fonts.regular, color: colors.error }}>{error}</Text>}
        </ScrollView>
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}
