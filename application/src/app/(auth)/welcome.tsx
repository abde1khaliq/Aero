import { useRouter } from "expo-router";
import { Image, Pressable, StyleSheet, Text, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { Logo } from "../../components/Logo";
import { Button, colors, fonts } from "../../components/ui";

export default function WelcomePage() {
  const router = useRouter();
  return (
    <View style={s.screen}>
      <View style={s.hero}>
        <Image source={require("../../../assets/images/welcome-collage.png")} style={s.collage} />
      </View>
      <SafeAreaView edges={["bottom"]} style={s.body}>
        <Logo />
        <Text style={s.title}>Every photo, kept at home.</Text>
        <Text style={s.subtitle}>Back up your camera roll and share albums with your family.</Text>
        <View style={s.actions}>
          <Button title="Get started" onPress={() => router.push("/register")} />
          <Pressable accessibilityRole="button" onPress={() => router.push("/login")} style={s.link}>
            <Text style={s.linkText}>I already have an account</Text>
          </Pressable>
        </View>
      </SafeAreaView>
    </View>
  );
}

const s = StyleSheet.create({
  screen: { flex: 1, backgroundColor: colors.bg },
  hero: { flex: 1, overflow: "hidden" },
  collage: { position: "absolute", bottom: 0, width: "100%", height: undefined, aspectRatio: 1170 / 1050 },
  body: { paddingHorizontal: 26 },
  title: { marginTop: 20, fontFamily: fonts.bold, fontSize: 34, lineHeight: 38, letterSpacing: -1.2, color: colors.ink },
  subtitle: { marginTop: 12, fontFamily: fonts.regular, fontSize: 17, lineHeight: 24, color: colors.muted },
  actions: { marginTop: 48, marginBottom: 12 },
  link: { paddingVertical: 16, alignItems: "center" },
  linkText: { fontFamily: fonts.medium, fontSize: 16, color: colors.ink },
});
