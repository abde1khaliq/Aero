import { Image } from "expo-image";
import { useCallback, useEffect, useMemo, useState } from "react";
import {
  FlatList,
  Modal,
  Pressable,
  RefreshControl,
  StyleSheet,
  Text,
  useWindowDimensions,
  View,
} from "react-native";
import { SafeAreaView, useSafeAreaInsets } from "react-native-safe-area-context";
import Svg, { Path } from "react-native-svg";
import { EmptyPhotosState, ErrorState, SkeletonGrid } from "@/components/PhotoGridStates";
import { Button, colors, fonts } from "@/components/ui";
import { ApiError, fetchUserImages, getImageSource, getUserEmailFromToken, ImageItem } from "@/lib/api";
import { useAuth } from "@/lib/auth";

const GRID_GAP = 2;

function formatHeaderDate() {
  return new Intl.DateTimeFormat("en-GB", {
    weekday: "long",
    day: "numeric",
    month: "long",
  }).format(new Date());
}

function PhotoTile({
  item,
  token,
  size,
  isLastInRow,
}: {
  item: ImageItem;
  token: string;
  size: number;
  isLastInRow: boolean;
}) {
  const [failed, setFailed] = useState(false);

  return (
    <View
      style={[
        s.tile,
        {
          width: size,
          height: size,
          marginRight: isLastInRow ? 0 : GRID_GAP,
          marginBottom: GRID_GAP,
        },
      ]}
    >
      {failed ? (
        <View style={s.tileFallback}>
          <Svg width={20} height={20} viewBox="0 0 24 24" fill="none">
            <Path
              d="M4 16L8.5 11.5C9.3 10.7 10.7 10.7 11.5 11.5L16 16M14 14L15.5 12.5C16.3 11.7 17.7 11.7 18.5 12.5L20 14M6 20H18C19.1 20 20 19.1 20 18V6C20 4.9 19.1 4 18 4H6C4.9 4 4 4.9 4 6V18C4 19.1 4.9 20 6 20Z"
              stroke={colors.muted}
              strokeWidth={1.6}
              strokeLinecap="round"
              strokeLinejoin="round"
            />
          </Svg>
        </View>
      ) : (
        <Image
          source={getImageSource(item.image_url, token)}
          style={StyleSheet.absoluteFill}
          contentFit="cover"
          transition={200}
          onError={() => setFailed(true)}
        />
      )}
    </View>
  );
}

export default function HomePage() {
  const { token, logout } = useAuth();
  const { width } = useWindowDimensions();
  const insets = useSafeAreaInsets();

  const [images, setImages] = useState<ImageItem[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState<{ message: string; unauthorized: boolean } | null>(null);
  const [accountOpen, setAccountOpen] = useState(false);

  const email = useMemo(() => getUserEmailFromToken(token), [token]);
  const initial = useMemo(() => (email ? email.charAt(0).toUpperCase() : "A"), [email]);
  const dateLabel = useMemo(() => formatHeaderDate(), []);
  const tileSize = Math.floor((width - GRID_GAP * 2) / 3);

  const loadImages = useCallback(
    async (mode: "initial" | "refresh", signal?: AbortSignal) => {
      if (!token) return;
      if (mode === "initial") setLoading(true);
      else setRefreshing(true);

      try {
        const items = await fetchUserImages(token, signal);
        setImages(items);
        setError(null);
      } catch (e) {
        if (e instanceof Error && e.name === "AbortError") return;
        const unauthorized = e instanceof ApiError && e.status === 401;
        const message = e instanceof Error ? e.message : "Something went wrong while loading your photos.";
        setError({ message, unauthorized });
      } finally {
        setLoading(false);
        setRefreshing(false);
      }
    },
    [token]
  );

  useEffect(() => {
    const controller = new AbortController();
    loadImages("initial", controller.signal);
    return () => controller.abort();
  }, [loadImages]);

  const header = (
    <View style={s.header}>
      <View style={s.headerLeft}>
        <Text style={s.dateText}>{dateLabel}</Text>
        <Text style={s.title}>Photos</Text>
      </View>

      <Pressable
        accessibilityRole="button"
        accessibilityLabel="Account menu"
        onPress={() => setAccountOpen(true)}
        style={({ pressed }) => [s.avatar, pressed && { opacity: 0.8 }]}
      >
        <Text style={s.avatarText}>{initial}</Text>
      </Pressable>
    </View>
  );

  return (
    <SafeAreaView edges={["top"]} style={s.screen}>
      {header}

      {error && images !== null && (
        <View style={s.banner}>
          <Text style={s.bannerText} numberOfLines={2}>
            {error.message}
          </Text>
          <Pressable
            accessibilityRole="button"
            onPress={() => (error.unauthorized ? logout() : loadImages("refresh"))}
            hitSlop={8}
          >
            <Text style={s.bannerAction}>{error.unauthorized ? "Sign in" : "Retry"}</Text>
          </Pressable>
        </View>
      )}

      {loading && images === null ? (
        <SkeletonGrid />
      ) : error && images === null ? (
        <ErrorState
          message={error.message}
          unauthorized={error.unauthorized}
          onRetry={() => loadImages("initial")}
          onSignOut={logout}
        />
      ) : !images || images.length === 0 ? (
        <EmptyPhotosState />
      ) : (
        <FlatList
          data={images}
          keyExtractor={(item) => String(item.id)}
          numColumns={3}
          showsVerticalScrollIndicator={false}
          contentContainerStyle={{ paddingBottom: insets.bottom + 104 }}
          refreshControl={
            <RefreshControl
              refreshing={refreshing}
              onRefresh={() => loadImages("refresh")}
              tintColor={colors.blue}
              colors={[colors.blue]}
            />
          }
          renderItem={({ item, index }) => (
            <PhotoTile
              item={item}
              token={token ?? ""}
              size={tileSize}
              isLastInRow={(index + 1) % 3 === 0}
            />
          )}
        />
      )}

      <Modal visible={accountOpen} transparent animationType="fade" onRequestClose={() => setAccountOpen(false)}>
        <Pressable style={s.modalBackdrop} onPress={() => setAccountOpen(false)}>
          <Pressable style={s.modalCard} onPress={() => {}}>
            <View style={s.modalHeader}>
              <View style={[s.avatar, s.modalAvatar]}>
                <Text style={s.avatarText}>{initial}</Text>
              </View>
              <View style={{ flex: 1 }}>
                <Text style={s.modalTitle}>Account</Text>
                {!!email && (
                  <Text style={s.modalEmail} numberOfLines={1}>
                    {email}
                  </Text>
                )}
              </View>
            </View>

            <Button
              title="Sign out"
              onPress={() => {
                setAccountOpen(false);
                logout();
              }}
            />

            <Pressable accessibilityRole="button" onPress={() => setAccountOpen(false)} style={s.closeBtn}>
              <Text style={s.closeText}>Cancel</Text>
            </Pressable>
          </Pressable>
        </Pressable>
      </Modal>
    </SafeAreaView>
  );
}

const s = StyleSheet.create({
  screen: {
    flex: 1,
    backgroundColor: colors.bg,
  },
  header: {
    flexDirection: "row",
    alignItems: "flex-end",
    justifyContent: "space-between",
    paddingHorizontal: 20,
    paddingTop: 6,
    paddingBottom: 14,
  },
  headerLeft: {
    gap: 2,
  },
  dateText: {
    fontFamily: fonts.regular,
    fontSize: 15,
    color: colors.muted,
  },
  title: {
    fontFamily: fonts.bold,
    fontSize: 34,
    lineHeight: 40,
    letterSpacing: -1,
    color: colors.ink,
  },
  avatar: {
    width: 36,
    height: 36,
    borderRadius: 18,
    backgroundColor: "#D98468",
    alignItems: "center",
    justifyContent: "center",
    marginBottom: 4,
  },
  avatarText: {
    fontFamily: fonts.semi,
    fontSize: 16,
    color: "#FFFFFF",
  },
  banner: {
    marginHorizontal: 16,
    marginBottom: 10,
    paddingHorizontal: 14,
    paddingVertical: 10,
    borderRadius: 12,
    backgroundColor: "#FDECEC",
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    gap: 12,
  },
  bannerText: {
    flex: 1,
    fontFamily: fonts.regular,
    fontSize: 13,
    color: colors.error,
  },
  bannerAction: {
    fontFamily: fonts.semi,
    fontSize: 13,
    color: colors.blue,
  },
  tile: {
    backgroundColor: "#ECECE8",
    overflow: "hidden",
  },
  tileFallback: {
    flex: 1,
    alignItems: "center",
    justifyContent: "center",
    backgroundColor: "#ECECE8",
  },
  modalBackdrop: {
    flex: 1,
    backgroundColor: "rgba(17, 17, 20, 0.35)",
    justifyContent: "center",
    paddingHorizontal: 24,
  },
  modalCard: {
    backgroundColor: colors.bg,
    borderRadius: 22,
    padding: 22,
    gap: 16,
    borderWidth: 1,
    borderColor: colors.line,
  },
  modalHeader: {
    flexDirection: "row",
    alignItems: "center",
    gap: 12,
  },
  modalAvatar: {
    width: 44,
    height: 44,
    borderRadius: 22,
    marginBottom: 0,
  },
  modalTitle: {
    fontFamily: fonts.semi,
    fontSize: 18,
    color: colors.ink,
  },
  modalEmail: {
    fontFamily: fonts.regular,
    fontSize: 14,
    color: colors.muted,
  },
  closeBtn: {
    paddingVertical: 10,
    alignItems: "center",
  },
  closeText: {
    fontFamily: fonts.medium,
    fontSize: 15,
    color: colors.muted,
  },
});
