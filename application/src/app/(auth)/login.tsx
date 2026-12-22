import { View, Text } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";

export default function LoginPage() {
  return (
    <SafeAreaView edges={["top", "bottom"]}>
      <View>
        <Text>Welcome Back</Text>
        <Text>Sign In to continue</Text>
      </View>
    </SafeAreaView>
  )
}
