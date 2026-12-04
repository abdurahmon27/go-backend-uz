# Vazifa: borish-qaytish marshruti — LeetCode 234, O(1) qoʻshimcha xotira

`palindrome.go` ichidagi `isPalindrome(head *ListNode) bool`ni qayta yozing.

Masala oʻz soʻzlarimizda. Kuryer marshrutidagi bekatlar raqamlari bogʻlangan roʻyxatda (`ListNode`, darsdagi tur).
Marshrut oldindan va orqadan bir xil oʻqiladimi (masalan `3 → 1 → 4 → 1 → 3`), shuni qaytaring.
Asl masalada tugunlar 1 … 10⁵ ta, qiymatlar 0 … 9. Biz boʻsh roʻyxatni (`nil`) ham qoʻshdik: javob `true`.

```text
[3 1 4 1 3]    → true
[3 1 4 4 1 3]  → true
[3 1 4 3]      → false
[7]            → true
```

Starter **javobi toʻgʻri**, lekin qiymatlarni slice'ga koʻchiradi: bu O(n) qoʻshimcha xotira. Vazifa:

1. **O(1) qoʻshimcha xotira:** yangi slice, map, massiv yoki tugun yaratmang. Checker `testing.AllocsPerRun` bilan
   1000 va 100 000 (asl masalaning eng kattasi) tugunli roʻyxatda bitta chaqiruvdagi xotira ajratishlarni sanaydi
   (DSA-B.02): **0** boʻlishi kerak. Oldindan sigʻim berilgan slice yoki stack'dagi qatʼiy massiv kichik n'da
   ajratishsiz oʻtib ketishi mumkin, lekin 100 000 da ushlanadi.
2. **Roʻyxatni oʻz holiga qaytaring** (asl masalada bu talab yoʻq, biz qoʻshdik): chaqiruvdan keyin har tugunning
   `Next`i avvalgi joyini koʻrsatsin va `Val`lar oʻzgarmasin. Chaqiruvchi roʻyxatni keyin ham ishlatadi
   (DSA-A.03: kirishni buzmaslik). Erta `return` tiklashni oʻtkazib yubormasin.
3. O(n) vaqt — talab, lekin checker vaqtni **tekshirmaydi** (vaqtga qarab hukm chiqarmaymiz); O(n²) yechim testdan
   oʻtadi, lekin vazifa bajarilmagan hisoblanadi. Rekursiv yechim ham ajratishsiz oʻtadi, lekin stack'da O(n)
   xotira ishlatadi (rekursiya DSA-A.05 da).

Tekshirish (Go 1.27.4, C kompilyatorisiz):

```bash
GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test ./...
```

Hozir starter shu xabar bilan yiqiladi:

```text
TASK.md: isPalindrome 1000 tugunli roʻyxatda har chaqiruvda 9 marta xotira ajratdi (qiymatlarni koʻchirish = O(n) qoʻshimcha xotira). Vazifa O(1) qoʻshimcha xotira: 0 ajratish kutilgan
```

Checker yana misollar, chekka holatlar (1 va 2 tugun, juft va toq uzunlik) va qatʼiy seed'li 3000 ta tasodifiy
roʻyxatni mustaqil oracle bilan solishtiradi. Vaqtga qarab hukm chiqarmaydi. Testlarni oʻzgartirmang.
Tugallangan yechim `solution/` ichida.

Maslahatlar:

1. Darsdagi fast/slow: fast ikki qadam, slow bir qadam. Yechimdagi `fast.Next != nil && fast.Next.Next != nil` shartida slow birinchi yarim oxirida
   (toq uzunlikda markazda) toʻxtaydi.
   Juft va toq uzunlikni qogʻozda tekshiring (`[1 2]`, `[1 2 3]`).
2. Ikkinchi yarmini `reverseList` bilan teskari qilsangiz, ikki yarmni boshidan bir qadamdan solishtirish mumkin.
3. Solishtirgandan keyin ikkinchi yarmini yana `reverseList` bilan qaytaring. Qaysi tugun uni koʻrsatishi kerak?
   Teskari qilishni qayerdan boshlaganingizga qarab, birinchi yarmning oxirgi tuguni uni hali ham koʻrsatayotgan
   boʻlishi yoki qayta ulash kerak boʻlishi mumkin — qogʻozda tekshiring.

Asl masala: https://leetcode.com/problems/palindrome-linked-list/

Darsdagi asl masalalar (vazifa ularning kodini koʻchirish emas):

Asl masala: https://leetcode.com/problems/reverse-linked-list/

Asl masala: https://leetcode.com/problems/linked-list-cycle/

Asl masala: https://leetcode.com/problems/linked-list-cycle-ii/
