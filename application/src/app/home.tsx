import { Text } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { Button } from "@/components/ui";
import { useAuth } from "@/lib/auth";

export default function HomePage() {
  const { logout } = useAuth();
  return (
    <SafeAreaView style={{ flex: 1, padding: 26, gap: 16 }}>
      <Text>Home Page</Text>
      <Button title="Sign out" onPress={logout} />
    </SafeAreaView>
  );
}
