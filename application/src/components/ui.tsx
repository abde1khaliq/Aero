import { Pressable, StyleSheet, Text, TextInput, TextInputProps, View } from "react-native";

export const colors = { bg: "#F8F8F6", blue: "#0041FE", ink: "#111114", muted: "#55545C", line: "#DEDED9", error: "#B42318" };
export const fonts = { regular: "Onest_400Regular", medium: "Onest_500Medium", semi: "Onest_600SemiBold", bold: "Onest_700Bold" };

export function Button({ title, onPress, busy }: { title: string; onPress: () => void; busy?: boolean }) {
  return (
    <Pressable accessibilityRole="button" disabled={busy} onPress={onPress}
      style={({ pressed }) => [s.button, (pressed || busy) && { opacity: 0.7 }]}>
      <Text style={s.buttonText}>{busy ? "Please wait…" : title}</Text>
    </Pressable>
  );
}

export function Field({ label, ...props }: TextInputProps & { label: string }) {
  return (
    <View style={{ gap: 6 }}>
      <Text style={s.label}>{label}</Text>
      <TextInput accessibilityLabel={label} style={s.input} autoCapitalize="none" autoCorrect={false}
        placeholderTextColor={colors.muted} {...props} />
    </View>
  );
}

const s = StyleSheet.create({
  button: { height: 52, borderRadius: 14, backgroundColor: colors.blue, alignItems: "center", justifyContent: "center" },
  buttonText: { color: "#fff", fontFamily: fonts.semi, fontSize: 16 },
  label: { fontFamily: fonts.medium, fontSize: 14, color: colors.ink },
  input: { height: 52, borderWidth: 1, borderColor: colors.line, borderRadius: 14, paddingHorizontal: 16, backgroundColor: "#fff", fontFamily: fonts.regular, fontSize: 16, color: colors.ink },
});
