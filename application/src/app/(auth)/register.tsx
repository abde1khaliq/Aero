import { useState } from "react";
import { AuthScreen } from "../../components/AuthScreen";
import { Button, Field } from "../../components/ui";
import { useAuth } from "../../lib/auth";

export default function RegisterPage() {
  const { register } = useAuth();
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit() {
    if (username.trim().length < 8) return setError("Username needs at least 8 characters.");
    if (!email.includes("@")) return setError("Enter a valid email address.");
    if (password.length < 8) return setError("Password needs at least 8 characters.");
    setError("");
    setBusy(true);
    try {
      await register(username.trim(), email.trim(), password);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Couldn't create your account.");
      setBusy(false);
    }
  }

  return (
    <AuthScreen title="Create your account" error={error}>
      <Field label="Username" value={username} onChangeText={setUsername} autoComplete="username-new" placeholder="At least 8 characters" />
      <Field label="Email" value={email} onChangeText={setEmail} keyboardType="email-address" autoComplete="email" />
      <Field label="Password" value={password} onChangeText={setPassword} secureTextEntry autoComplete="new-password" placeholder="At least 8 characters" onSubmitEditing={submit} />
      <Button title="Create account" onPress={submit} busy={busy} />
    </AuthScreen>
  );
}
