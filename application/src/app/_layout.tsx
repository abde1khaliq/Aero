import { Stack, useRouter } from "expo-router";
import { useEffect } from "react";

export default function RootLayout() {
  const router = useRouter()

  let auth = false;
  useEffect(() => {
    if (!auth) {
      router.push("/(auth)/register")
    } else {
      router.push("/home")
    }
  })
  return <Stack screenOptions={{headerShown: false}}>
    <Stack.Screen name="(auth)"/>
  </Stack>;
}
