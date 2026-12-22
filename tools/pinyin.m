#import <Foundation/Foundation.h>
// Extract per-character pronunciations from the local macOS transliterator.
int main(void) {
    @autoreleasepool {
        char in[16];
        while (fgets(in,sizeof in,stdin)) @autoreleasepool {
            NSString *ch = [[NSString stringWithUTF8String:in] stringByTrimmingCharactersInSet:NSCharacterSet.newlineCharacterSet];
            NSMutableString *py = [ch mutableCopy];
            CFStringTransform((__bridge CFMutableStringRef)py, NULL,kCFStringTransformMandarinLatin, false);
            NSString *v = [py decomposedStringWithCanonicalMapping];
            v = [v stringByReplacingOccurrencesOfString:@"u\u0308" withString:@"v"];
            v = [v stringByFoldingWithOptions:NSDiacriticInsensitiveSearch locale:nil];
            printf("%s %s\n", ch.UTF8String, v.UTF8String);
        }
    }
}
