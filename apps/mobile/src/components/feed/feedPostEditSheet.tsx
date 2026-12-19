import { useEffect, useState } from "react";
import { Modal, Pressable, ScrollView, StyleSheet, TextInput, View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";

import { postsService } from "@/services/content/posts.service";
import { showToast } from "@/store/toast.store";
import type { Post } from "@/types";
import { KeyboardAwareForm } from "@/components/ui/keyboardAwareForm";
import { Text } from "@/components/ui/text";
import { makeThemedStyles, useTheme } from "@/theme";
import { SensitiveContentGate } from "./sensitiveContentGate";

export function FeedPostEditSheet({ post, mode, onClose }: { readonly post: Post | null; readonly mode: "edit" | "history" | null; readonly onClose: () => void }) {
  const { colors } = useTheme();
  const styles = useStyles();
  const queryClient = useQueryClient();
  const [text, setText] = useState(post?.text ?? "");
  const [history, setHistory] = useState<readonly { readonly text: string; readonly editedAt: string; readonly expiresAt: string }[]>([]);
  const [historyForPostId, setHistoryForPostId] = useState<string | null>(null);
  const [now, setNow] = useState(Date.now());
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  useEffect(() => setText(post?.text ?? ""), [post?.id, post?.text, mode]);
  useEffect(() => {
    if (post === null || mode !== "history") return;
    let active = true;
    setLoading(true);
    setHistory([]);
    setHistoryForPostId(null);
    void postsService.fetchPostEditHistory(post.id).then((rows) => { if (active) { setHistory(rows); setHistoryForPostId(post.id); } }).catch(() => { if (active) showToast("Could not load edit history", { tone: "error" }); }).finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [post?.id, mode]);
  useEffect(() => {
    if (mode !== "history") return;
    const currentHistory = historyForPostId === post?.id ? history : [];
    const nextExpiry = currentHistory.map((entry) => Date.parse(entry.expiresAt)).filter((expiry) => expiry > now).sort((left, right) => left - right)[0];
    if (nextExpiry === undefined) return;
    const timer = setTimeout(() => setNow(Date.now()), Math.min(2_147_000_000, Math.max(0, nextExpiry - now + 1)));
    return () => clearTimeout(timer);
  }, [history, historyForPostId, mode, now, post?.id]);
  const save = async () => {
    if (post === null || saving || text.trim() === post.text || text.length > 2200) return;
    setSaving(true);
    try {
      const updated = await postsService.editFeedPost(post.id, text);
      queryClient.setQueryData(["post", post.id], updated);
      await Promise.all([queryClient.invalidateQueries({ queryKey: ["feed"] }), queryClient.invalidateQueries({ queryKey: ["clips"] }), queryClient.invalidateQueries({ queryKey: ["users", post.author.id, "posts"] }), queryClient.invalidateQueries({ queryKey: ["posts", post.id, "link-preview"] })]);
      showToast("Post updated", { tone: "success" });
      onClose();
    } catch {
      showToast("Could not update post. Refresh and try again.", { tone: "error" });
    } finally {
      setSaving(false);
    }
  };
  return (
    <Modal visible={post !== null && mode !== null} transparent animationType="slide" onRequestClose={onClose}>
      <View style={styles.scrim}>
        <View style={styles.sheet}>
          <View style={styles.header}><Text size={18} weight={700}>{mode === "history" ? "Edit history" : "Edit post"}</Text><Pressable accessibilityRole="button" onPress={onClose}><Text color={colors.primary}>Close</Text></Pressable></View>
          {mode === "edit" ? <>
            <Text size={13} color={colors.textMuted}>Only original feed post text can be edited. Reels are not editable here.</Text>
            <KeyboardAwareForm style={styles.editForm} contentContainerStyle={styles.editFormContent}>
              <TextInput accessibilityLabel="Post text" multiline maxLength={2200} value={text} onChangeText={setText} style={styles.input} textAlignVertical="top" />
              <Text size={12} color={colors.textMuted}>{text.length}/2200</Text>
              <Pressable accessibilityRole="button" disabled={saving || text.trim() === post?.text} onPress={() => void save()} style={[styles.save, (saving || text.trim() === post?.text) && styles.disabled]}><Text color={colors.white} weight={700}>{saving ? "Saving…" : "Save changes"}</Text></Pressable>
            </KeyboardAwareForm>
          </> : <>
            <Text size={13} color={colors.textMuted}>Previous versions are available for 30 days after each edit.</Text>
            <SensitiveContentGate postId={post?.id ?? ""} sensitive={post?.sensitive}>
              <ScrollView style={styles.history}>{loading ? <Text>Loading edit history…</Text> : historyForPostId !== post?.id ? <Text>No previous versions are available.</Text> : history.filter((entry) => Date.parse(entry.expiresAt) > now).length === 0 ? <Text>No previous versions are available.</Text> : history.filter((entry) => Date.parse(entry.expiresAt) > now).map((entry) => <View key={`${entry.editedAt}-${entry.text}`} style={styles.entry}><Text size={12} color={colors.textMuted}>{new Date(entry.editedAt).toLocaleString()}</Text><Text>{entry.text || "(No text)"}</Text></View>)}</ScrollView>
            </SensitiveContentGate>
          </>}
        </View>
      </View>
    </Modal>
  );
}

const useStyles = makeThemedStyles((colors) => StyleSheet.create({
  scrim: { flex: 1, justifyContent: "flex-end", backgroundColor: "rgba(0,0,0,0.42)" },
  sheet: { maxHeight: "88%", padding: 20, gap: 14, borderTopLeftRadius: 20, borderTopRightRadius: 20, backgroundColor: colors.surface },
  editForm: { height: 280 },
  editFormContent: { gap: 14 },
  header: { flexDirection: "row", alignItems: "center", justifyContent: "space-between" },
  input: { minHeight: 140, maxHeight: 280, padding: 12, borderWidth: 1, borderColor: colors.divider, borderRadius: 12, color: colors.text, backgroundColor: colors.elevated, fontSize: 16 },
  save: { alignItems: "center", padding: 13, borderRadius: 10, backgroundColor: colors.primary },
  disabled: { opacity: 0.5 },
  history: { maxHeight: 420 },
  entry: { gap: 8, paddingVertical: 14, borderBottomWidth: 1, borderBottomColor: colors.divider },
} as const));
